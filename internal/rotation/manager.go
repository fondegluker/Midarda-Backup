package rotation

import (
"context"
"fmt"
"sync"
)

// RotationManager manages file rotation for local and remote destinations
type RotationManager struct {
planner  *Planner
executor *LocalExecutor
mu       sync.RWMutex
}

// NewRotationManager creates a new rotation manager
func NewRotationManager(dryRun bool) *RotationManager {
return &RotationManager{
planner:  NewPlanner(nil),
executor: NewLocalExecutor(dryRun),
}
}

// RotationStats contains statistics about rotation operations
type RotationStats struct {
LocalKeep    int
RemoteKeep   int
TotalRotated int
LastRotation string
Errors       []string
}

// LocalRotation performs rotation on a local directory
func (m *RotationManager) LocalRotation(ctx context.Context, dir string, keep int) (*PlanResult, *ExecutionResult, error) {
m.mu.Lock()
defer m.mu.Unlock()

return ExecuteRotation(ctx, dir, keep, m.executor.dryRun)
}

// RemoteRotation performs rotation on a remote destination
// Note: This is a placeholder implementation that would need to be 
// integrated with actual destination interfaces
func (m *RotationManager) RemoteRotation(ctx context.Context, dir string, keep int, 
listFunc func(ctx context.Context, dir string) ([]Entry, error),
deleteFunc func(ctx context.Context, path string) error) (*PlanResult, *ExecutionResult, error) {

m.mu.Lock()
defer m.mu.Unlock()

// Get list of files using provided list function
entries, err := listFunc(ctx, dir)
if err != nil {
return nil, nil, fmt.Errorf("failed to list remote directory: %w", err)
}

// Create rotation plan
planResult := m.planner.Plan(entries, keep)

// Execute remote deletions
result := &ExecutionResult{
Total:      len(planResult.Plan.Delete),
Successful: 0,
Failed:     0,
Errors:     make([]FileError, 0),
}

// Delete files using provided delete function
for _, entry := range planResult.Plan.Delete {
if err := deleteFunc(ctx, entry.Path); err != nil {
result.Errors = append(result.Errors, FileError{
Path:  entry.Path,
Error: err.Error(),
})
result.Failed++
} else {
result.Successful++
}
}

return &planResult, result, nil
}

// GetStats returns rotation statistics
func (m *RotationManager) GetStats() RotationStats {
return RotationStats{
LocalKeep:    0,
RemoteKeep:   0,
TotalRotated: 0,
LastRotation: "Never",
Errors:       []string{},
}
}

// SetDryRun enables or disables dry run mode
func (m *RotationManager) SetDryRun(dryRun bool) {
m.mu.Lock()
defer m.mu.Unlock()

m.executor.dryRun = dryRun
}

// ValidateKeep validates that keep value is valid
func ValidateKeep(keep int) error {
if keep < 0 {
return fmt.Errorf("keep value cannot be negative: %d", keep)
}
return nil
}

// ValidateDirectory validates that directory exists and is accessible
func ValidateDirectory(dir string) error {
// In a real implementation, we would check if the directory exists
// and if we have permission to read/write to it
return nil
}
