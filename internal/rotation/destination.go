package rotation

import (
"context"
"fmt"
"path/filepath"
"sync"
)

// DestinationRotator handles independent rotation for destinations
type DestinationRotator struct {
localManager  *RotationManager
remoteManager *RotationManager
mu            sync.RWMutex
}

// NewDestinationRotator creates a new destination rotator
func NewDestinationRotator(dryRun bool) *DestinationRotator {
return &DestinationRotator{
localManager:  NewRotationManager(dryRun),
remoteManager: NewRotationManager(dryRun),
}
}

// DestinationInfo contains information about a destination for rotation
type DestinationInfo struct {
Name           string
Type           string // "local" or "remote"
Path           string
Keep           int
ListFunc       func(ctx context.Context, dir string) ([]Entry, error)
DeleteFunc     func(ctx context.Context, path string) error
LastRotated    string
RotationCount  int
}

// RotationResult contains results of destination rotation
type RotationResult struct {
DestinationName string
DestinationType string
PlanResult      *PlanResult
ExecResult      *ExecutionResult
Error           error
Success         bool
}

// RotateDestination performs rotation for a single destination
func (r *DestinationRotator) RotateDestination(ctx context.Context, info DestinationInfo) RotationResult {
r.mu.Lock()
defer r.mu.Unlock()

result := RotationResult{
DestinationName: info.Name,
DestinationType: info.Type,
}

// Validate keep value
if err := ValidateKeep(info.Keep); err != nil {
result.Error = fmt.Errorf("invalid keep value for destination %s: %w", info.Name, err)
result.Success = false
return result
}

// Perform rotation based on destination type
if info.Type == "local" {
planResult, execResult, err := r.localManager.LocalRotation(ctx, info.Path, info.Keep)
result.PlanResult = planResult
result.ExecResult = execResult
result.Error = err
result.Success = err == nil
} else if info.Type == "remote" {
// For remote destinations, we need list and delete functions
if info.ListFunc == nil || info.DeleteFunc == nil {
result.Error = fmt.Errorf("remote destination %s requires list and delete functions", info.Name)
result.Success = false
return result
}

planResult, execResult, err := r.remoteManager.RemoteRotation(ctx, info.Path, info.Keep, 
info.ListFunc, info.DeleteFunc)
result.PlanResult = planResult
result.ExecResult = execResult
result.Error = err
result.Success = err == nil
} else {
result.Error = fmt.Errorf("unknown destination type: %s", info.Type)
result.Success = false
}

return result
}

// RotateMultipleDestinations performs rotation for multiple destinations independently
func (r *DestinationRotator) RotateMultipleDestinations(ctx context.Context, destinations []DestinationInfo) []RotationResult {
results := make([]RotationResult, len(destinations))

var wg sync.WaitGroup
resultChan := make(chan RotationResult, len(destinations))

// Rotate each destination independently
for i, dest := range destinations {
wg.Add(1)
go func(idx int, destInfo DestinationInfo) {
defer wg.Done()

result := r.RotateDestination(ctx, destInfo)
resultChan <- result
}(i, dest)
}

// Wait for all rotations to complete
wg.Wait()
close(resultChan)

// Collect results
idx := 0
for result := range resultChan {
results[idx] = result
idx++
}

return results
}

// RotateLocalSubdirectories rotates all subdirectories in a source directory
func (r *DestinationRotator) RotateLocalSubdirectories(ctx context.Context, sourceDir string, keep int) ([]RotationResult, error) {
// List all subdirectories
entries, err := ListDirectory(sourceDir)
if err != nil {
return nil, fmt.Errorf("failed to list source directory: %w", err)
}

// Filter to only include directories
var subdirs []DestinationInfo
for _, entry := range entries {
if entry.IsDir {
subdirInfo := DestinationInfo{
Name:        filepath.Base(entry.Path),
Type:        "local",
Path:        entry.Path,
Keep:        keep,
LastRotated: "Never",
}
subdirs = append(subdirs, subdirInfo)
}
}

// Rotate each subdirectory independently
results := r.RotateMultipleDestinations(ctx, subdirs)

return results, nil
}

// Summary contains summary statistics for rotation operations
type Summary struct {
TotalDestinations   int
Successful          int
Failed              int
TotalFilesKept      int
TotalFilesDeleted   int
TotalErrors         int
DestinationResults  []DestinationSummary
}

// DestinationSummary contains summary for a single destination
type DestinationSummary struct {
Name       string
Type       string
Success    bool
FilesKept  int
FilesDeleted int
Error      string
}

// GetSummary creates a summary from rotation results
func GetSummary(results []RotationResult) Summary {
summary := Summary{
TotalDestinations: len(results),
DestinationResults: make([]DestinationSummary, len(results)),
}

for i, result := range results {
destSummary := DestinationSummary{
Name:    result.DestinationName,
Type:    result.DestinationType,
Success: result.Success,
Error:   "",
}

if result.Error != nil {
destSummary.Error = result.Error.Error()
summary.Failed++
} else {
summary.Successful++
}

if result.PlanResult != nil {
destSummary.FilesKept = len(result.PlanResult.Plan.Keep)
destSummary.FilesDeleted = len(result.PlanResult.Plan.Delete)
summary.TotalFilesKept += destSummary.FilesKept
summary.TotalFilesDeleted += destSummary.FilesDeleted
}

if result.ExecResult != nil {
summary.TotalErrors += len(result.ExecResult.Errors)
}

summary.DestinationResults[i] = destSummary
}

return summary
}

// SetDryRun enables or disables dry run mode for all managers
func (r *DestinationRotator) SetDryRun(dryRun bool) {
r.mu.Lock()
defer r.mu.Unlock()

r.localManager.SetDryRun(dryRun)
r.remoteManager.SetDryRun(dryRun)
}

// CreateLocalDestinationInfo creates destination info for local rotation
func CreateLocalDestinationInfo(name, path string, keep int) DestinationInfo {
return DestinationInfo{
Name:        name,
Type:        "local",
Path:        path,
Keep:        keep,
LastRotated: "Never",
}
}

// CreateRemoteDestinationInfo creates destination info for remote rotation
func CreateRemoteDestinationInfo(name, path string, keep int, 
listFunc func(ctx context.Context, dir string) ([]Entry, error),
deleteFunc func(ctx context.Context, path string) error) DestinationInfo {

return DestinationInfo{
Name:       name,
Type:       "remote",
Path:       path,
Keep:       keep,
ListFunc:   listFunc,
DeleteFunc: deleteFunc,
LastRotated: "Never",
}
}
