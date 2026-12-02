package rotation

import (
"context"
"fmt"
"path/filepath"
"sort"
"time"
)

// RotationPlan represents a plan for file rotation
type RotationPlan struct {
Keep   []Entry
Delete []Entry
}

// PlanResult contains the result of planning rotation
type PlanResult struct {
Plan      RotationPlan
Total     int
Regular   int
Filtered  int
Timestamp time.Time
}

// Rotator defines the interface for rotation planning and execution
type Rotator interface {
Plan(entries []Entry, keep int) PlanResult
ExecuteLocal(ctx context.Context, plan RotationPlan) error
ExecuteRemote(ctx context.Context, dst interface{}, plan RotationPlan) error
}

// Planner implements deterministic rotation planning
type Planner struct {
// Configuration options
excludePatterns []string
}

// NewPlanner creates a new rotation planner
func NewPlanner(excludePatterns []string) *Planner {
if excludePatterns == nil {
excludePatterns = []string{}
}
return &Planner{
excludePatterns: excludePatterns,
}
}

// Plan creates a deterministic rotation plan
func (p *Planner) Plan(entries []Entry, keep int) PlanResult {
now := time.Now()

// Filter entries to only include regular files
var regularFiles []Entry
for _, entry := range entries {
if entry.IsRegularFile() {
regularFiles = append(regularFiles, entry)
}
}

// Sort files: ModTime DESC, NormalizedPath ASC
sort.Slice(regularFiles, func(i, j int) bool {
ti := regularFiles[i].ModTime
tj := regularFiles[j].ModTime

// First sort by modification time descending
if !ti.Equal(tj) {
return ti.After(tj)
}

// Then by normalized path ascending
pi := regularFiles[i].NormalizedPath()
pj := regularFiles[j].NormalizedPath()
return pi < pj
})

// Calculate how many to keep
toKeep := keep
if keep < 0 {
toKeep = 0
}
if toKeep > len(regularFiles) {
toKeep = len(regularFiles)
}

// Create the plan
plan := RotationPlan{
Keep:   make([]Entry, toKeep),
Delete: make([]Entry, len(regularFiles)-toKeep),
}

// Copy to keep and delete arrays
copy(plan.Keep, regularFiles[:toKeep])
copy(plan.Delete, regularFiles[toKeep:])

return PlanResult{
Plan:      plan,
Total:     len(entries),
Regular:   len(regularFiles),
Filtered:  len(entries) - len(regularFiles),
Timestamp: now,
}
}

// IsExcluded checks if a file should be excluded from rotation
func (p *Planner) IsExcluded(entry Entry) bool {
filename := filepath.Base(entry.Path)

// Always exclude directories
if entry.IsDir {
return true
}

// Always exclude partial files
if entry.IsPartialFile() {
return true
}

// Check against exclude patterns
for _, pattern := range p.excludePatterns {
if matched, _ := filepath.Match(pattern, filename); matched {
return true
}
}

return false
}

// String returns a human-readable representation of the plan
func (p PlanResult) String() string {
return fmt.Sprintf("Rotation Plan: Total=%d, Regular=%d, Filtered=%d, Keep=%d, Delete=%d",
p.Total, p.Regular, p.Filtered, len(p.Plan.Keep), len(p.Plan.Delete))
}
