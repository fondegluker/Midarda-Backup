package watcher

import (
"fmt"
"path/filepath"
"strings"
"unicode/utf16"
)

// FileFilter implements file filtering logic
type FileFilter struct {
masks      []string
exclusions []string
caseSensitive bool
}

// NewFileFilter creates a new file filter
func NewFileFilter(masks []string) *FileFilter {
// Default exclusions
exclusions := []string{
".sha256",        // Sidecar files
".tmp", ".temp",  // Temporary files
".log",           // Log files
"~",              // Backup files (like file~)
}

return &FileFilter{
masks:      masks,
exclusions: exclusions,
caseSensitive: false, // Windows is case-insensitive for file matching
}
}

// ShouldProcess determines if a file should be processed
func (f *FileFilter) ShouldProcess(filePath string) bool {
filename := filepath.Base(filePath)

// Check exclusions first
if f.isExcluded(filename) {
return false
}

// Check if matches any mask
return f.matchesAnyMask(filename)
}

// isExcluded checks if a file should be excluded
func (f *FileFilter) isExcluded(filename string) bool {
filenameLower := strings.ToLower(filename)

// Check for excluded extensions
for _, exclusion := range f.exclusions {
if strings.HasSuffix(filenameLower, strings.ToLower(exclusion)) {
return true
}
}

// Exclude system files and hidden files
if strings.HasPrefix(filename, ".") || strings.HasPrefix(filename, "~") {
return true
}

// Exclude common backup patterns
if strings.Contains(filenameLower, "backup") && !strings.HasSuffix(filenameLower, ".bak") {
// Could be a directory or other backup file
return false // Let masks handle it
}

return false
}

// matchesAnyMask checks if filename matches any mask
func (f *FileFilter) matchesAnyMask(filename string) bool {
if len(f.masks) == 0 {
return true // No masks means accept all
}

for _, mask := range f.masks {
if f.matchesMask(filename, mask) {
return true
}
}

return false
}

// matchesMask checks if a filename matches a Windows-style mask
func (f *FileFilter) matchesMask(filename, mask string) bool {
// Windows file matching is case-insensitive
if !f.caseSensitive {
filename = strings.ToLower(filename)
mask = strings.ToLower(mask)
}

// Convert Windows mask to regex-like pattern
return f.windowsMaskMatch(filename, mask)
}

// windowsMaskMatch implements Windows-style wildcard matching
// Supports * (any characters) and ? (single character)
func (f *FileFilter) windowsMaskMatch(filename, mask string) bool {
// Handle empty cases
if mask == "" {
return filename == ""
}
if mask == "*" || mask == "*.*" {
return true
}

// Convert to runes for proper character handling
filenameRunes := []rune(filename)
maskRunes := []rune(mask)

return f.matchRunes(filenameRunes, maskRunes, 0, 0)
}

// matchRunes recursive matching function
func (f *FileFilter) matchRunes(filename, mask []rune, fIdx, mIdx int) bool {
// If we reached end of mask
if mIdx >= len(mask) {
return fIdx >= len(filename)
}

// Get current mask character
mChar := mask[mIdx]

switch mChar {
case '*':
// Handle multiple * as single *
for mIdx+1 < len(mask) && mask[mIdx+1] == '*' {
mIdx++
}

// * at the end matches everything
if mIdx == len(mask)-1 {
return true
}

// Try matching remaining filename with next mask character
for i := fIdx; i <= len(filename); i++ {
if f.matchRunes(filename, mask, i, mIdx+1) {
return true
}
}
return false

case '?':
// ? matches any single character
if fIdx >= len(filename) {
return false
}
return f.matchRunes(filename, mask, fIdx+1, mIdx+1)

default:
// Regular character must match
if fIdx >= len(filename) {
return false
}
if filename[fIdx] != mChar {
return false
}
return f.matchRunes(filename, mask, fIdx+1, mIdx+1)
}
}

// ValidateMasks validates mask patterns
func (f *FileFilter) ValidateMasks() error {
if len(f.masks) == 0 {
return fmt.Errorf("at least one file mask is required")
}

for _, mask := range f.masks {
if err := f.validateMask(mask); err != nil {
return fmt.Errorf("invalid mask %q: %w", mask, err)
}
}

return nil
}

// validateMask validates a single mask pattern
func (f *FileFilter) validateMask(mask string) error {
if mask == "" {
return fmt.Errorf("mask cannot be empty")
}

// Check for invalid characters
for _, r := range mask {
if r < 32 || r == '<' || r == '>' || r == ':' || r == '"' || r == '|' || r == '?' || r == '*' {
// ? and * are allowed, others are not
if r != '?' && r != '*' {
return fmt.Errorf("invalid character %q in mask", string(r))
}
}
}

// Check for reasonable length
if len(mask) > 255 {
return fmt.Errorf("mask too long (max 255 characters)")
}

return nil
}

// MaskExamples returns example masks for common backup files
func MaskExamples() []string {
return []string{
"*.bak",      // SQL Server backup files
"*.trn",      // SQL Server transaction log backups
"*.mdf",      // SQL Server database files
"*.ldf",      // SQL Server log files
"*.backup",   // Generic backup files
"*.dump",     // Database dumps
"backup_*",   // Files starting with backup_
"*.tar.gz",   // Compressed backups
"*.zip",
"*.7z",
}
}

// PathFilter filters paths based on depth and other criteria
type PathFilter struct {
maxDepth    int
rootPath    string
allowHidden bool
}

// NewPathFilter creates a new path filter
func NewPathFilter(rootPath string, maxDepth int) *PathFilter {
return &PathFilter{
rootPath:    rootPath,
maxDepth:    maxDepth,
allowHidden: false,
}
}

// IsWithinDepth checks if a path is within allowed depth
func (pf *PathFilter) IsWithinDepth(filePath string) (bool, int) {
// Get relative path from root
relPath, err := filepath.Rel(pf.rootPath, filePath)
if err != nil {
return false, 0
}

// Check for path traversal
if strings.HasPrefix(relPath, "..") {
return false, 0
}

// Calculate depth
depth := strings.Count(relPath, string(filepath.Separator))

// Check if within max depth
return depth <= pf.maxDepth, depth
}

// IsValidPath checks if a path is valid for processing
func (pf *PathFilter) IsValidPath(filePath string) bool {
// Check if within depth
withinDepth, _ := pf.IsWithinDepth(filePath)
if !withinDepth {
return false
}

// Check for hidden files if not allowed
if !pf.allowHidden {
base := filepath.Base(filePath)
if strings.HasPrefix(base, ".") || strings.HasPrefix(base, "~") {
return false
}
}

// Check for valid filename (no invalid characters)
if !pf.isValidFilename(filepath.Base(filePath)) {
return false
}

return true
}

// isValidFilename checks if a filename contains valid characters
func (pf *PathFilter) isValidFilename(filename string) bool {
// Check for empty filename
if filename == "" || filename == "." || filename == ".." {
return false
}

// Check for invalid Windows filename characters
invalidChars := []rune{'<', '>', ':', '"', '|', '?', '*', '\\', '/'}
for _, r := range filename {
for _, invalid := range invalidChars {
if r == invalid {
return false
}
}
}

// Check for control characters
for _, r := range filename {
if r < 32 {
return false
}
}

return true
}

// FilterResult represents filtering result
type FilterResult struct {
ShouldProcess bool
Reason        string
Depth         int
MaskMatch     string
}

// FilterFile applies all filtering rules to a file
func FilterFile(filePath, rootPath string, masks []string, maxDepth int) FilterResult {
// Create filters
pathFilter := NewPathFilter(rootPath, maxDepth)
fileFilter := NewFileFilter(masks)

// Check path validity
if !pathFilter.IsValidPath(filePath) {
return FilterResult{
ShouldProcess: false,
Reason:        "Invalid path",
}
}

// Check depth
withinDepth, depth := pathFilter.IsWithinDepth(filePath)
if !withinDepth {
return FilterResult{
ShouldProcess: false,
Reason:        fmt.Sprintf("Path depth %d exceeds max depth %d", depth, maxDepth),
}
}

// Check file filter
if !fileFilter.ShouldProcess(filePath) {
return FilterResult{
ShouldProcess: false,
Reason:        "File does not match masks or is excluded",
}
}

return FilterResult{
ShouldProcess: true,
Reason:        "File passes all filters",
Depth:         depth,
MaskMatch:     findMatchingMask(filepath.Base(filePath), masks, fileFilter),
}
}

// findMatchingMask finds which mask matches the filename
func findMatchingMask(filename string, masks []string, filter *FileFilter) string {
for _, mask := range masks {
if filter.matchesMask(filename, mask) {
return mask
}
}
return ""
}

// Unicode-aware utilities for Windows paths
func utf16ToString(utf16Data []uint16) string {
runes := utf16.Decode(utf16Data)
return string(runes)
}

func stringToUTF16(s string) []uint16 {
return utf16.Encode([]rune(s))
}
