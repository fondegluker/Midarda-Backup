package rotation

import (
"testing"
"time"
)

func TestEntryIsPartialFile(t *testing.T) {
entry := Entry{
Path: "/path/to/.partial-file.txt",
}

if !entry.IsPartialFile() {
t.Errorf("Expected IsPartialFile() to return true for .partial-file.txt")
}

entry.Path = "/path/to/normal-file.txt"
if entry.IsPartialFile() {
t.Errorf("Expected IsPartialFile() to return false for normal-file.txt")
}
}

func TestEntryIsSidecar(t *testing.T) {
entry := Entry{
Path: "/path/to/backup.bak.sha256",
}

if !entry.IsSidecar() {
t.Errorf("Expected IsSidecar() to return true for .sha256 file")
}

entry.Path = "/path/to/backup.bak"
if entry.IsSidecar() {
t.Errorf("Expected IsSidecar() to return false for non-.sha256 file")
}
}

func TestPlannerPlan(t *testing.T) {
now := time.Now()
entries := []Entry{
{Path: "/dir/file3.txt", ModTime: now.Add(-3 * time.Hour), IsDir: false},
{Path: "/dir/.partial-temp.txt", ModTime: now.Add(-2 * time.Hour), IsDir: false},
{Path: "/dir/file1.txt", ModTime: now.Add(-1 * time.Hour), IsDir: false},
{Path: "/dir/subdir", ModTime: now.Add(-4 * time.Hour), IsDir: true},
{Path: "/dir/file2.txt", ModTime: now.Add(-2 * time.Hour), IsDir: false},
}

planner := NewPlanner(nil)
result := planner.Plan(entries, 2)

// Should keep 2 files (excluding directory and partial file)
if len(result.Plan.Keep) != 2 {
t.Errorf("Expected to keep 2 files, got %d", len(result.Plan.Keep))
}

// Should delete 1 file (file3.txt - oldest)
if len(result.Plan.Delete) != 1 {
t.Errorf("Expected to delete 1 file, got %d", len(result.Plan.Delete))
}

// Kept files should be file1.txt and file2.txt (newest)
if result.Plan.Keep[0].Path != "/dir/file1.txt" {
t.Errorf("Expected first kept file to be file1.txt, got %s", result.Plan.Keep[0].Path)
}
if result.Plan.Keep[1].Path != "/dir/file2.txt" {
t.Errorf("Expected second kept file to be file2.txt, got %s", result.Plan.Keep[1].Path)
}

// Deleted file should be file3.txt (oldest)
if result.Plan.Delete[0].Path != "/dir/file3.txt" {
t.Errorf("Expected deleted file to be file3.txt, got %s", result.Plan.Delete[0].Path)
}
}

func TestPlannerWithZeroKeep(t *testing.T) {
now := time.Now()
entries := []Entry{
{Path: "/dir/file1.txt", ModTime: now.Add(-1 * time.Hour), IsDir: false},
{Path: "/dir/file2.txt", ModTime: now.Add(-2 * time.Hour), IsDir: false},
{Path: "/dir/file3.txt", ModTime: now.Add(-3 * time.Hour), IsDir: false},
}

planner := NewPlanner(nil)
result := planner.Plan(entries, 0)

// With keep=0, should delete all files
if len(result.Plan.Keep) != 0 {
t.Errorf("Expected to keep 0 files with keep=0, got %d", len(result.Plan.Keep))
}

if len(result.Plan.Delete) != 3 {
t.Errorf("Expected to delete 3 files with keep=0, got %d", len(result.Plan.Delete))
}
}

func TestNormalizedPath(t *testing.T) {
entry := Entry{
Path: "C:\\Users\\Test\\File.txt",
}

normalized := entry.NormalizedPath()
expected := "c:/users/test/file.txt"

if normalized != expected {
t.Errorf("Expected normalized path %s, got %s", expected, normalized)
}
}
