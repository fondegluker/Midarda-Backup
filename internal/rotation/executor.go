package rotation

import (
"context"
"fmt"
"os"
"path/filepath"
"sync"
)

// LocalExecutor executes rotation plans on the local filesystem
type LocalExecutor struct {
dryRun bool
}

// NewLocalExecutor creates a new local executor
func NewLocalExecutor(dryRun bool) *LocalExecutor {
return &LocalExecutor{
dryRun: dryRun,
}
}

// Execute executes a rotation plan on the local filesystem
func (e *LocalExecutor) Execute(ctx context.Context, plan RotationPlan) (*ExecutionResult, error) {
result := &ExecutionResult{
Total:      len(plan.Delete),
Successful: 0,
Failed:     0,
Errors:     make([]FileError, 0),
}

var wg sync.WaitGroup
errorChan := make(chan FileError, len(plan.Delete))

// Process deletions in parallel
for _, entry := range plan.Delete {
wg.Add(1)
go func(entry Entry) {
defer wg.Done()

select {
case <-ctx.Done():
errorChan <- FileError{
Path:  entry.Path,
Error: ctx.Err().Error(),
}
return
default:
// Continue with deletion
}

if e.dryRun {
// In dry run mode, just log what would be deleted
fmt.Printf("[DRY RUN] Would delete: %s\n", entry.Path)
result.Successful++
return
}

// Actually delete the file
if err := os.Remove(entry.Path); err != nil {
errorChan <- FileError{
Path:  entry.Path,
Error: err.Error(),
}
} else {
result.Successful++
}
}(entry)
}

// Wait for all deletions to complete
wg.Wait()
close(errorChan)

// Collect errors
for err := range errorChan {
result.Errors = append(result.Errors, err)
result.Failed++
}

return result, nil
}

// FileError represents an error during file deletion
type FileError struct {
Path  string
Error string
}

// ExecutionResult represents the result of rotation execution
type ExecutionResult struct {
Total      int
Successful int
Failed     int
Errors     []FileError
}

// String returns a human-readable representation of the execution result
func (r *ExecutionResult) String() string {
if r.Failed == 0 {
return fmt.Sprintf("Execution completed: %d/%d files deleted successfully", r.Successful, r.Total)
}
return fmt.Sprintf("Execution completed: %d/%d files deleted successfully, %d failed", 
r.Successful, r.Total, r.Failed)
}

// ListDirectory lists all entries in a directory
func ListDirectory(dir string) ([]Entry, error) {
entries, err := os.ReadDir(dir)
if err != nil {
return nil, fmt.Errorf("failed to read directory %s: %w", dir, err)
}

result := make([]Entry, 0, len(entries))

for _, entry := range entries {
info, err := entry.Info()
if err != nil {
// Skip entries we can't stat
continue
}

path := filepath.Join(dir, entry.Name())

result = append(result, Entry{
Path:    path,
ModTime: info.ModTime(),
IsDir:   entry.IsDir(),
Size:    info.Size(),
})
}

return result, nil
}

// ExecuteRotation performs a complete rotation for a directory
func ExecuteRotation(ctx context.Context, dir string, keep int, dryRun bool) (*PlanResult, *ExecutionResult, error) {
// List directory entries
entries, err := ListDirectory(dir)
if err != nil {
return nil, nil, err
}

// Create planner and plan
planner := NewPlanner(nil)
planResult := planner.Plan(entries, keep)

// Execute the plan
executor := NewLocalExecutor(dryRun)
execResult, err := executor.Execute(ctx, planResult.Plan)
if err != nil {
return &planResult, nil, err
}

return &planResult, execResult, nil
}
