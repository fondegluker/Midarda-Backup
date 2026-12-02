package rotation

import (
"context"
"errors"
"testing"
)

func TestDestinationRotator(t *testing.T) {
rotator := NewDestinationRotator(true) // Dry run mode

// Create mock destination info
localDest := CreateLocalDestinationInfo("local-dir", "/test/local", 2)

// For remote destination, create mock functions
remoteDest := CreateRemoteDestinationInfo(
"remote-dest",
"/test/remote",
2,
func(ctx context.Context, dir string) ([]Entry, error) {
// Mock list function
return []Entry{
{Path: "/test/remote/file1.txt", IsDir: false},
{Path: "/test/remote/file2.txt", IsDir: false},
{Path: "/test/remote/file3.txt", IsDir: false},
}, nil
},
func(ctx context.Context, path string) error {
// Mock delete function
return nil
},
)

destinations := []DestinationInfo{localDest, remoteDest}

// Test rotating multiple destinations
results := rotator.RotateMultipleDestinations(context.Background(), destinations)

if len(results) != 2 {
t.Errorf("Expected 2 rotation results, got %d", len(results))
}

// Check that both destinations were processed
for i, result := range results {
if result.DestinationName == "" {
t.Errorf("Result %d has empty destination name", i)
}
}
}

func TestGetSummary(t *testing.T) {
results := []RotationResult{
{
DestinationName: "dest1",
DestinationType: "local",
Success:         true,
PlanResult: &PlanResult{
Plan: RotationPlan{
Keep:   []Entry{{}, {}}, // 2 files kept
Delete: []Entry{{}},     // 1 file deleted
},
},
ExecResult: &ExecutionResult{
Errors: []FileError{}, // No errors
},
},
{
DestinationName: "dest2",
DestinationType: "remote",
Success:         false,
Error:           errors.New("connection failed"),
PlanResult:      nil,
ExecResult:      nil,
},
}

summary := GetSummary(results)

if summary.TotalDestinations != 2 {
t.Errorf("Expected 2 total destinations, got %d", summary.TotalDestinations)
}

if summary.Successful != 1 {
t.Errorf("Expected 1 successful destination, got %d", summary.Successful)
}

if summary.Failed != 1 {
t.Errorf("Expected 1 failed destination, got %d", summary.Failed)
}

if summary.TotalFilesKept != 2 {
t.Errorf("Expected 2 total files kept, got %d", summary.TotalFilesKept)
}

if summary.TotalFilesDeleted != 1 {
t.Errorf("Expected 1 total file deleted, got %d", summary.TotalFilesDeleted)
}

if len(summary.DestinationResults) != 2 {
t.Errorf("Expected 2 destination results in summary, got %d", len(summary.DestinationResults))
}
}

func TestCreateDestinationInfo(t *testing.T) {
localInfo := CreateLocalDestinationInfo("backup-dir", "/var/backup", 10)

if localInfo.Name != "backup-dir" {
t.Errorf("Expected name 'backup-dir', got %s", localInfo.Name)
}

if localInfo.Type != "local" {
t.Errorf("Expected type 'local', got %s", localInfo.Type)
}

if localInfo.Path != "/var/backup" {
t.Errorf("Expected path '/var/backup', got %s", localInfo.Path)
}

if localInfo.Keep != 10 {
t.Errorf("Expected keep=10, got %d", localInfo.Keep)
}
}
