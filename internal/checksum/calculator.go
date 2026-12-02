package checksum

import (
"context"
"crypto/sha256"
"encoding/hex"
"fmt"
"io"
"os"
"path/filepath"
"strings"
"sync"
"time"
)

// ChecksumCalculator calculates file checksums
type ChecksumCalculator interface {
// Calculate calculates SHA-256 checksum for a file
Calculate(ctx context.Context, filePath string) (string, error)

// CalculateStream calculates checksum from a stream
CalculateStream(ctx context.Context, reader io.Reader) (string, error)

// Verify verifies file checksum
Verify(ctx context.Context, filePath, expectedChecksum string) (bool, error)
}

// SidecarManager manages sidecar files
type SidecarManager interface {
// Create creates sidecar file for a backup file
Create(ctx context.Context, backupPath, checksum string) error

// Read reads checksum from sidecar file
Read(ctx context.Context, backupPath string) (string, error)

// Verify verifies backup file against sidecar
Verify(ctx context.Context, backupPath string) (bool, error)

// Delete deletes sidecar file
Delete(ctx context.Context, backupPath string) error
}

// SHA256Calculator implements ChecksumCalculator using SHA-256
type SHA256Calculator struct {
bufferSize int64
mu         sync.Mutex
}

// NewSHA256Calculator creates a new SHA-256 calculator
func NewSHA256Calculator() *SHA256Calculator {
return &SHA256Calculator{
bufferSize: 64 * 1024, // 64KB buffer
}
}

// Calculate calculates SHA-256 checksum for a file
func (c *SHA256Calculator) Calculate(ctx context.Context, filePath string) (string, error) {
// Open file
file, err := os.Open(filePath)
if err != nil {
return "", fmt.Errorf("failed to open file: %w", err)
}
defer file.Close()

// Get file info for progress reporting
info, err := file.Stat()
if err != nil {
return "", fmt.Errorf("failed to stat file: %w", err)
}

fmt.Printf("Calculating SHA-256 for: %s (size: %d bytes)\n", 
filepath.Base(filePath), info.Size())

// Create SHA-256 hash
hash := sha256.New()

// Copy file content to hash
buffer := make([]byte, c.bufferSize)
totalRead := int64(0)

for {
select {
case <-ctx.Done():
return "", ctx.Err()
default:
// Continue reading
}

n, err := file.Read(buffer)
if n > 0 {
hash.Write(buffer[:n])
totalRead += int64(n)

// Report progress every 10MB
if totalRead/(10*1024*1024) > (totalRead-int64(n))/(10*1024*1024) {
percent := float64(totalRead) / float64(info.Size()) * 100
fmt.Printf("  Progress: %.1f%% (%d/%d bytes)\n", 
percent, totalRead, info.Size())
}
}

if err == io.EOF {
break
}

if err != nil {
return "", fmt.Errorf("failed to read file: %w", err)
}
}

// Calculate final checksum
checksum := hex.EncodeToString(hash.Sum(nil))

fmt.Printf("  SHA-256: %s\n", checksum)
fmt.Printf("  ✓ Checksum calculation complete\n")

return checksum, nil
}

// CalculateStream calculates checksum from a stream
func (c *SHA256Calculator) CalculateStream(ctx context.Context, reader io.Reader) (string, error) {
hash := sha256.New()
buffer := make([]byte, c.bufferSize)
totalRead := int64(0)

for {
select {
case <-ctx.Done():
return "", ctx.Err()
default:
// Continue reading
}

n, err := reader.Read(buffer)
if n > 0 {
hash.Write(buffer[:n])
totalRead += int64(n)
}

if err == io.EOF {
break
}

if err != nil {
return "", fmt.Errorf("failed to read stream: %w", err)
}
}

return hex.EncodeToString(hash.Sum(nil)), nil
}

// Verify verifies file checksum
func (c *SHA256Calculator) Verify(ctx context.Context, filePath, expectedChecksum string) (bool, error) {
// Calculate actual checksum
actualChecksum, err := c.Calculate(ctx, filePath)
if err != nil {
return false, fmt.Errorf("failed to calculate checksum: %w", err)
}

// Compare checksums
match := strings.EqualFold(actualChecksum, expectedChecksum)

if match {
fmt.Printf("✓ Checksum verification passed for: %s\n", filepath.Base(filePath))
} else {
fmt.Printf("✗ Checksum verification failed for: %s\n", filepath.Base(filePath))
fmt.Printf("  Expected: %s\n", expectedChecksum)
fmt.Printf("  Actual:   %s\n", actualChecksum)
}

return match, nil
}

// SidecarFileManager implements SidecarManager
type SidecarFileManager struct {
checksumCalculator ChecksumCalculator
}

// NewSidecarFileManager creates a new sidecar file manager
func NewSidecarFileManager() *SidecarFileManager {
return &SidecarFileManager{
checksumCalculator: NewSHA256Calculator(),
}
}

// Create creates sidecar file for a backup file
func (m *SidecarFileManager) Create(ctx context.Context, backupPath, checksum string) error {
// Validate inputs
if backupPath == "" {
return fmt.Errorf("backup path is empty")
}
if checksum == "" {
return fmt.Errorf("checksum is empty")
}

// Get filename
filename := filepath.Base(backupPath)

// Create sidecar content
// Format: <64 lowercase hex characters><two spaces><basename>\n
content := fmt.Sprintf("%s  %s\n", strings.ToLower(checksum), filename)

// Create sidecar path
sidecarPath := backupPath + ".sha256"

fmt.Printf("Creating sidecar file: %s\n", filepath.Base(sidecarPath))

// Write atomically
return m.writeAtomic(sidecarPath, []byte(content))
}

// Read reads checksum from sidecar file
func (m *SidecarFileManager) Read(ctx context.Context, backupPath string) (string, error) {
sidecarPath := backupPath + ".sha256"

// Read file
content, err := os.ReadFile(sidecarPath)
if err != nil {
return "", fmt.Errorf("failed to read sidecar file: %w", err)
}

// Parse content
lines := strings.Split(strings.TrimSpace(string(content)), "\n")
if len(lines) == 0 {
return "", fmt.Errorf("sidecar file is empty")
}

// Parse first line
firstLine := strings.TrimSpace(lines[0])
parts := strings.Split(firstLine, "  ") // Two spaces separator
if len(parts) != 2 {
return "", fmt.Errorf("invalid sidecar format: expected 'checksum  filename'")
}

checksum := strings.TrimSpace(parts[0])
filename := strings.TrimSpace(parts[1])

// Validate filename matches
expectedFilename := filepath.Base(backupPath)
if filename != expectedFilename {
return "", fmt.Errorf("filename mismatch in sidecar: expected %s, got %s", 
expectedFilename, filename)
}

// Validate checksum format (64 hex characters)
if len(checksum) != 64 {
return "", fmt.Errorf("invalid checksum length: expected 64 characters, got %d", 
len(checksum))
}

// Validate hex characters
if !isHexString(checksum) {
return "", fmt.Errorf("invalid checksum format: not a hex string")
}

return checksum, nil
}

// Verify verifies backup file against sidecar
func (m *SidecarFileManager) Verify(ctx context.Context, backupPath string) (bool, error) {
// Read checksum from sidecar
expectedChecksum, err := m.Read(ctx, backupPath)
if err != nil {
return false, fmt.Errorf("failed to read sidecar: %w", err)
}

// Verify file checksum
return m.checksumCalculator.Verify(ctx, backupPath, expectedChecksum)
}

// Delete deletes sidecar file
func (m *SidecarFileManager) Delete(ctx context.Context, backupPath string) error {
sidecarPath := backupPath + ".sha256"

fmt.Printf("Deleting sidecar file: %s\n", filepath.Base(sidecarPath))

err := os.Remove(sidecarPath)
if err != nil && !os.IsNotExist(err) {
return fmt.Errorf("failed to delete sidecar file: %w", err)
}

return nil
}

// writeAtomic writes file atomically
func (m *SidecarFileManager) writeAtomic(filePath string, data []byte) error {
// Create temporary file
tempPath := filePath + ".tmp"

// Write to temporary file
if err := os.WriteFile(tempPath, data, 0644); err != nil {
return fmt.Errorf("failed to write temporary file: %w", err)
}

// Rename temporary file to final name (atomic on most systems)
if err := os.Rename(tempPath, filePath); err != nil {
// Clean up temporary file
os.Remove(tempPath)
return fmt.Errorf("failed to rename temporary file: %w", err)
}

return nil
}

// isHexString checks if string contains only hex characters
func isHexString(s string) bool {
for _, r := range strings.ToLower(s) {
if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
return false
}
}
return true
}

// ChecksumResult represents checksum calculation result
type ChecksumResult struct {
FilePath      string
Checksum      string
Error         error
Duration      time.Duration
Size          int64
SidecarCreated bool
}

// BatchChecksumCalculator calculates checksums for multiple files
type BatchChecksumCalculator struct {
calculator ChecksumCalculator
sidecarMgr SidecarManager
maxWorkers int
}

// NewBatchChecksumCalculator creates a new batch calculator
func NewBatchChecksumCalculator(calculator ChecksumCalculator, sidecarMgr SidecarManager) *BatchChecksumCalculator {
return &BatchChecksumCalculator{
calculator: calculator,
sidecarMgr: sidecarMgr,
maxWorkers: 3,
}
}

// CalculateBatch calculates checksums for multiple files
func (b *BatchChecksumCalculator) CalculateBatch(ctx context.Context, filePaths []string) ([]ChecksumResult, error) {
results := make([]ChecksumResult, 0, len(filePaths))

// Worker pool
type job struct {
path string
}

type result struct {
path   string
checksum string
err    error
}

jobs := make(chan job, len(filePaths))
// workerResults := make(chan result, len(filePaths)) // Unused variable

// Start workers
var wg sync.WaitGroup
for i := 0; i < b.maxWorkers; i++ {
wg.Add(1)
go func(workerID int) {
defer wg.Done()
for j := range jobs {
startTime := time.Now()
checksum, err := b.calculator.Calculate(ctx, j.path)
duration := time.Since(startTime)

// Create sidecar if checksum calculation succeeded
var sidecarCreated bool
if err == nil {
sidecarErr := b.sidecarMgr.Create(ctx, j.path, checksum)
sidecarCreated = (sidecarErr == nil)
}

// Get file size
var size int64
if info, err := os.Stat(j.path); err == nil {
size = info.Size()
}

results = append(results, ChecksumResult{
FilePath:      j.path,
Checksum:      checksum,
Error:         err,
Duration:      duration,
Size:          size,
SidecarCreated: sidecarCreated,
})
}
}(i)
}

// Send jobs
for _, path := range filePaths {
jobs <- job{path: path}
}
close(jobs)

// Wait for workers
wg.Wait()

return results, nil
}

// VerificationResult represents verification result
type VerificationResult struct {
FilePath    string
Verified    bool
Error       error
Duration    time.Duration
Checksum    string
}

// BatchVerifier verifies multiple files
type BatchVerifier struct {
calculator ChecksumCalculator
sidecarMgr SidecarManager
maxWorkers int
}

// NewBatchVerifier creates a new batch verifier
func NewBatchVerifier(calculator ChecksumCalculator, sidecarMgr SidecarManager) *BatchVerifier {
return &BatchVerifier{
calculator: calculator,
sidecarMgr: sidecarMgr,
maxWorkers: 3,
}
}

// VerifyBatch verifies multiple files
func (b *BatchVerifier) VerifyBatch(ctx context.Context, filePaths []string) ([]VerificationResult, error) {
results := make([]VerificationResult, 0, len(filePaths))

// Worker pool
type job struct {
path string
}

jobs := make(chan job, len(filePaths))
workerResults := make(chan VerificationResult, len(filePaths))

// Start workers
var wg sync.WaitGroup
for i := 0; i < b.maxWorkers; i++ {
wg.Add(1)
go func(workerID int) {
defer wg.Done()
for j := range jobs {
startTime := time.Now()
verified, err := b.sidecarMgr.Verify(ctx, j.path)
duration := time.Since(startTime)

var checksum string
if verified {
if cs, err := b.sidecarMgr.Read(ctx, j.path); err == nil {
checksum = cs
}
}

workerResults <- VerificationResult{
FilePath: j.path,
Verified: verified,
Error:    err,
Duration: duration,
Checksum: checksum,
}
}
}(i)
}

// Send jobs
for _, path := range filePaths {
jobs <- job{path: path}
}
close(jobs)

// Wait for workers
go func() {
wg.Wait()
close(workerResults)
}()

// Collect results
for result := range workerResults {
results = append(results, result)
}

return results, nil
}

// ProgressReporter reports checksum calculation progress
type ProgressReporter struct {
mu           sync.Mutex
totalFiles   int
completed    int
failed       int
startTime    time.Time
lastReport   time.Time
reportInterval time.Duration
}

// NewProgressReporter creates a new progress reporter
func NewProgressReporter(totalFiles int) *ProgressReporter {
return &ProgressReporter{
totalFiles:     totalFiles,
startTime:      time.Now(),
lastReport:     time.Now(),
reportInterval: 5 * time.Second,
}
}

// Update updates progress
func (p *ProgressReporter) Update(completed, failed int) {
p.mu.Lock()
defer p.mu.Unlock()

p.completed = completed
p.failed = failed

// Report progress periodically
now := time.Now()
if now.Sub(p.lastReport) >= p.reportInterval {
p.report()
p.lastReport = now
}
}

// report reports current progress
func (p *ProgressReporter) report() {
elapsed := time.Since(p.startTime)
percent := float64(p.completed+p.failed) / float64(p.totalFiles) * 100

fmt.Printf("[Progress] %d/%d files (%.1f%%) - %d succeeded, %d failed - elapsed: %v\n",
p.completed+p.failed, p.totalFiles, percent, p.completed, p.failed, elapsed.Round(time.Second))
}

// Done marks completion
func (p *ProgressReporter) Done() {
p.mu.Lock()
defer p.mu.Unlock()

elapsed := time.Since(p.startTime)
fmt.Printf("[Complete] Processed %d files in %v - %d succeeded, %d failed\n",
p.totalFiles, elapsed.Round(time.Second), p.completed, p.failed)
}
