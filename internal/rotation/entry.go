package rotation

import (
"path/filepath"
"strings"
"time"
)

// Entry represents a directory entry (file or directory)
type Entry struct {
Path    string
ModTime time.Time
IsDir   bool
Size    int64
}

// IsPartialFile returns true if the entry is a partial/temporary file
func (e Entry) IsPartialFile() bool {
filename := filepath.Base(e.Path)
return strings.HasPrefix(filename, ".partial-")
}

// IsSidecar returns true if the entry is a sidecar file
func (e Entry) IsSidecar() bool {
filename := filepath.Base(e.Path)
return strings.HasSuffix(filename, ".sha256")
}

// NormalizedPath returns a normalized version of the path for sorting
func (e Entry) NormalizedPath() string {
// Convert to lowercase and use forward slashes for consistent sorting
return strings.ToLower(strings.ReplaceAll(e.Path, "\\", "/"))
}

// IsRegularFile returns true if the entry is a regular file (not directory or partial)
func (e Entry) IsRegularFile() bool {
return !e.IsDir && !e.IsPartialFile()
}
