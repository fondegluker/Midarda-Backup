package stabilize

import (
"context"
"fmt"
"os"
"time"
)

// Stabilizer ensures files are stable before processing
type Stabilizer interface {
// WaitReady waits for a file to become stable
WaitReady(ctx context.Context, path string, delay time.Duration) (FileIdentity, error)

// IsStable checks if a file is currently stable
IsStable(path string) (bool, FileIdentity, error)

// Reset resets stabilization state for a file
Reset(path string) error
}

// FileIdentity uniquely identifies a file
type FileIdentity struct {
CanonicalPath string
Size          int64
ModTime       time.Time
FileID        uint64
Checksum      string // Optional checksum
}

// StabilizerConfig contains stabilizer configuration
type StabilizerConfig struct {
DefaultDelay    time.Duration
MaxRetries      int
RetryInterval   time.Duration
CheckInterval   time.Duration
SizeTolerance   int64 // Bytes
TimeTolerance   time.Duration
}

// FileStabilizer implements Stabilizer
type FileStabilizer struct {
config      StabilizerConfig
fileStates  map[string]fileState
}

type fileState struct {
lastCheck    time.Time
lastSize     int64
lastModTime  time.Time
stableSince  time.Time
isStable     bool
retryCount   int
}

// NewFileStabilizer creates a new file stabilizer
func NewFileStabilizer(config StabilizerConfig) *FileStabilizer {
if config.DefaultDelay == 0 {
config.DefaultDelay = 5 * time.Second
}
if config.MaxRetries == 0 {
config.MaxRetries = 3
}
if config.RetryInterval == 0 {
config.RetryInterval = 1 * time.Second
}
if config.CheckInterval == 0 {
config.CheckInterval = 100 * time.Millisecond
}
if config.SizeTolerance == 0 {
config.SizeTolerance = 0 // Exact match required
}
if config.TimeTolerance == 0 {
config.TimeTolerance = 1 * time.Second
}

return &FileStabilizer{
config:     config,
fileStates: make(map[string]fileState),
}
}

// WaitReady waits for a file to become stable
func (s *FileStabilizer) WaitReady(ctx context.Context, path string, delay time.Duration) (FileIdentity, error) {
if delay == 0 {
delay = s.config.DefaultDelay
}

fmt.Printf("Waiting for file to stabilize: %s (delay: %v)\n", path, delay)

// Initial check
identity, err := s.getFileIdentity(path)
if err != nil {
return FileIdentity{}, fmt.Errorf("failed to get initial file identity: %w", err)
}

// Wait for stabilization period
select {
case <-ctx.Done():
return FileIdentity{}, ctx.Err()
case <-time.After(delay):
// Check if file changed during wait
newIdentity, err := s.getFileIdentity(path)
if err != nil {
return FileIdentity{}, fmt.Errorf("failed to get file identity after delay: %w", err)
}

// Check if file is stable
if !s.identitiesMatch(identity, newIdentity) {
// File changed during stabilization, reset and retry
s.Reset(path)
return s.WaitReady(ctx, path, delay)
}

// File is stable
s.markStable(path, newIdentity)
return newIdentity, nil
}
}

// IsStable checks if a file is currently stable
func (s *FileStabilizer) IsStable(path string) (bool, FileIdentity, error) {
state, exists := s.fileStates[path]
if !exists {
// Not tracked yet
identity, err := s.getFileIdentity(path)
if err != nil {
return false, FileIdentity{}, err
}
return false, identity, nil
}

if !state.isStable {
// Check current state
currentIdentity, err := s.getFileIdentity(path)
if err != nil {
return false, FileIdentity{}, err
}

// Compare with last known stable state
lastIdentity := FileIdentity{
Size:    state.lastSize,
ModTime: state.lastModTime,
}

if s.identitiesMatch(lastIdentity, currentIdentity) {
// File has been stable since last check
if time.Since(state.lastCheck) >= s.config.DefaultDelay {
s.markStable(path, currentIdentity)
return true, currentIdentity, nil
}
} else {
// File changed, reset state
s.Reset(path)
}

return false, currentIdentity, nil
}

// File was marked stable, verify it hasn't changed
currentIdentity, err := s.getFileIdentity(path)
if err != nil {
// File may have been deleted
s.Reset(path)
return false, FileIdentity{}, err
}

// Get last stable identity
lastIdentity := FileIdentity{
Size:    state.lastSize,
ModTime: state.lastModTime,
}

if s.identitiesMatch(lastIdentity, currentIdentity) {
return true, currentIdentity, nil
}

// File changed after being marked stable
s.Reset(path)
return false, currentIdentity, nil
}

// Reset resets stabilization state for a file
func (s *FileStabilizer) Reset(path string) error {
delete(s.fileStates, path)
fmt.Printf("Reset stabilization state for: %s\n", path)
return nil
}

// getFileIdentity gets file identity information
func (s *FileStabilizer) getFileIdentity(path string) (FileIdentity, error) {
info, err := os.Stat(path)
if err != nil {
return FileIdentity{}, fmt.Errorf("failed to stat file: %w", err)
}

// In real implementation, get FileID via Windows API
// For simulation, use size + mtime
fileID := uint64(info.Size()) ^ uint64(info.ModTime().UnixNano())

return FileIdentity{
CanonicalPath: path,
Size:          info.Size(),
ModTime:       info.ModTime(),
FileID:        fileID,
}, nil
}

// identitiesMatch checks if two file identities match within tolerance
func (s *FileStabilizer) identitiesMatch(a, b FileIdentity) bool {
// Check size within tolerance
sizeDiff := a.Size - b.Size
if sizeDiff < 0 {
sizeDiff = -sizeDiff
}
if sizeDiff > s.config.SizeTolerance {
return false
}

// Check modification time within tolerance
timeDiff := a.ModTime.Sub(b.ModTime)
if timeDiff < 0 {
timeDiff = -timeDiff
}
if timeDiff > s.config.TimeTolerance {
return false
}

// Check FileID if available
if a.FileID != 0 && b.FileID != 0 && a.FileID != b.FileID {
return false
}

return true
}

// markStable marks a file as stable
func (s *FileStabilizer) markStable(path string, identity FileIdentity) {
s.fileStates[path] = fileState{
lastCheck:    time.Now(),
lastSize:     identity.Size,
lastModTime:  identity.ModTime,
stableSince:  time.Now(),
isStable:     true,
retryCount:   0,
}

fmt.Printf("File marked as stable: %s (size: %d, mtime: %v)\n", 
path, identity.Size, identity.ModTime.Format("2006-01-02 15:04:05"))
}

// StabilizationManager manages multiple file stabilizations
type StabilizationManager struct {
stabilizer Stabilizer
queue      chan stabilizationRequest
results    chan stabilizationResult
}

type stabilizationRequest struct {
path  string
delay time.Duration
ctx   context.Context
}

type stabilizationResult struct {
path     string
identity FileIdentity
err      error
}

// NewStabilizationManager creates a new stabilization manager
func NewStabilizationManager(stabilizer Stabilizer) *StabilizationManager {
manager := &StabilizationManager{
stabilizer: stabilizer,
queue:      make(chan stabilizationRequest, 100),
results:    make(chan stabilizationResult, 100),
}

go manager.processQueue()

return manager
}

// RequestStabilization requests file stabilization
func (m *StabilizationManager) RequestStabilization(ctx context.Context, path string, delay time.Duration) error {
select {
case <-ctx.Done():
return ctx.Err()
case m.queue <- stabilizationRequest{path: path, delay: delay, ctx: ctx}:
return nil
}
}

// GetResult gets a stabilization result
func (m *StabilizationManager) GetResult() (string, FileIdentity, error) {
result := <-m.results
return result.path, result.identity, result.err
}

// processQueue processes stabilization requests
func (m *StabilizationManager) processQueue() {
for req := range m.queue {
identity, err := m.stabilizer.WaitReady(req.ctx, req.path, req.delay)
m.results <- stabilizationResult{
path:     req.path,
identity: identity,
err:      err,
}
}
}

// BatchStabilizer stabilizes multiple files concurrently
type BatchStabilizer struct {
stabilizer Stabilizer
maxWorkers int
}

// NewBatchStabilizer creates a new batch stabilizer
func NewBatchStabilizer(stabilizer Stabilizer, maxWorkers int) *BatchStabilizer {
if maxWorkers <= 0 {
maxWorkers = 5
}

return &BatchStabilizer{
stabilizer: stabilizer,
maxWorkers: maxWorkers,
}
}

// StabilizeFiles stabilizes multiple files concurrently
func (b *BatchStabilizer) StabilizeFiles(ctx context.Context, files []string, delay time.Duration) (map[string]FileIdentity, map[string]error) {
results := make(map[string]FileIdentity)
errors := make(map[string]error)

// Use worker pool pattern
type job struct {
path string
}

type result struct {
path     string
identity FileIdentity
err      error
}

jobs := make(chan job, len(files))
workerResults := make(chan result, len(files))

// Start workers
for i := 0; i < b.maxWorkers; i++ {
go func(workerID int) {
for j := range jobs {
identity, err := b.stabilizer.WaitReady(ctx, j.path, delay)
workerResults <- result{
path:     j.path,
identity: identity,
err:      err,
}
}
}(i)
}

// Send jobs
for _, file := range files {
jobs <- job{path: file}
}
close(jobs)

// Collect results
for i := 0; i < len(files); i++ {
res := <-workerResults
if res.err != nil {
errors[res.path] = res.err
} else {
results[res.path] = res.identity
}
}

return results, errors
}
