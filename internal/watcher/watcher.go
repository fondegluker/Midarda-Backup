package watcher

import (
"context"
"fmt"
"path/filepath"
"time"
)

// FileWatcher monitors directory changes
type FileWatcher interface {
// Start starts watching the directory
Start(ctx context.Context) error

// Stop stops watching
Stop() error

// Events returns channel for file events
Events() <-chan FileEvent

// Errors returns channel for errors
Errors() <-chan error
}

// FileEvent represents a file system change event
type FileEvent struct {
Path     string
Action   FileAction
Size     int64
ModTime  time.Time
IsDir    bool
FilterResult FilterResult
}

// FileAction represents the type of file system action
type FileAction string

const (
FileCreated FileAction = "created"
FileModified FileAction = "modified"
FileRenamed  FileAction = "renamed"
FileDeleted  FileAction = "deleted"
)

// WatcherConfig contains watcher configuration
type WatcherConfig struct {
WatchPath      string
WatchDepth     int
FileMasks      []string
PollInterval   time.Duration
BufferSize     int
}

// DirectoryWatcher implements FileWatcher for directory monitoring
type DirectoryWatcher struct {
config    WatcherConfig
events    chan FileEvent
errors    chan error
stop      chan struct{}
running   bool
filter    *FileFilter
pathFilter *PathFilter
}

// NewDirectoryWatcher creates a new directory watcher
func NewDirectoryWatcher(config WatcherConfig) *DirectoryWatcher {
// Validate configuration
if config.WatchDepth < 0 || config.WatchDepth > 3 {
config.WatchDepth = 3 // Default to root + 2 levels
}
if config.PollInterval == 0 {
config.PollInterval = 1 * time.Second
}
if config.BufferSize == 0 {
config.BufferSize = 100
}

filter := NewFileFilter(config.FileMasks)
pathFilter := NewPathFilter(config.WatchPath, config.WatchDepth)

return &DirectoryWatcher{
config:  config,
events:  make(chan FileEvent, config.BufferSize),
errors:  make(chan error, 10),
stop:    make(chan struct{}),
running: false,
filter:  filter,
pathFilter: pathFilter,
}
}

// Start starts the directory watcher
func (w *DirectoryWatcher) Start(ctx context.Context) error {
if w.running {
return fmt.Errorf("watcher already running")
}

// Validate masks
if err := w.filter.ValidateMasks(); err != nil {
return fmt.Errorf("invalid file masks: %w", err)
}

w.running = true
go w.watchLoop(ctx)

fmt.Printf("Started watching directory: %s (depth: %d, masks: %v)\n", 
w.config.WatchPath, w.config.WatchDepth, w.config.FileMasks)
return nil
}

// Stop stops the directory watcher
func (w *DirectoryWatcher) Stop() error {
if !w.running {
return fmt.Errorf("watcher not running")
}

close(w.stop)
w.running = false

fmt.Println("Stopped directory watcher")
return nil
}

// Events returns the events channel
func (w *DirectoryWatcher) Events() <-chan FileEvent {
return w.events
}

// Errors returns the errors channel
func (w *DirectoryWatcher) Errors() <-chan error {
return w.errors
}

// watchLoop is the main watching loop
func (w *DirectoryWatcher) watchLoop(ctx context.Context) {
defer close(w.events)
defer close(w.errors)

ticker := time.NewTicker(w.config.PollInterval)
defer ticker.Stop()

// Initial scan
w.scanDirectory()

for {
select {
case <-ctx.Done():
return
case <-w.stop:
return
case <-ticker.C:
w.scanDirectory()
}
}
}

// scanDirectory scans the directory for changes
func (w *DirectoryWatcher) scanDirectory() {
// In real implementation with ReadDirectoryChangesW:
// 1. Open directory handle with FILE_LIST_DIRECTORY access
// 2. Use ReadDirectoryChangesW with overlapped I/O
// 3. Process change notifications
// 4. Handle buffer overflow

// For simulation, generate test events
w.generateTestEvents()
}

// generateTestEvents generates test file events for demonstration
func (w *DirectoryWatcher) generateTestEvents() {
testFiles := []struct {
name string
size int64
isDir bool
}{
{"database_backup_20241215_120000.bak", 1024 * 1024 * 500, false}, // 500MB
{"transaction_log_20241215_120000.trn", 1024 * 1024 * 50, false},  // 50MB
{"database_backup_20241215_120000.sha256", 128, false},           // Sidecar file
{"temp_backup.tmp", 1024 * 1024 * 10, false},                    // Temp file
{"backup_20241215.zip", 1024 * 1024 * 200, false},               // ZIP file
{"logs", 0, true},                                               // Directory
{"config.ini", 1024, false},                                     // Config file (not a backup)
}

for _, testFile := range testFiles {
filePath := filepath.Join(w.config.WatchPath, testFile.name)

// Apply filtering
filterResult := FilterFile(filePath, w.config.WatchPath, w.config.FileMasks, w.config.WatchDepth)

// Only send event if file should be processed
if filterResult.ShouldProcess {
w.events <- FileEvent{
Path:     filePath,
Action:   FileCreated,
Size:     testFile.size,
ModTime:  time.Now(),
IsDir:    testFile.isDir,
FilterResult: filterResult,
}

fmt.Printf("Detected file: %s (size: %d, mask: %s)\n", 
testFile.name, testFile.size, filterResult.MaskMatch)
} else {
fmt.Printf("Filtered out: %s (reason: %s)\n", 
testFile.name, filterResult.Reason)
}
}
}

// WindowsWatcher implements FileWatcher using Windows ReadDirectoryChangesW API
type WindowsWatcher struct {
DirectoryWatcher
}

// NewWindowsWatcher creates a new Windows-specific watcher
func NewWindowsWatcher(config WatcherConfig) *WindowsWatcher {
return &WindowsWatcher{
DirectoryWatcher: *NewDirectoryWatcher(config),
}
}

// ReadDirectoryChangesWConfig contains Windows-specific configuration
type ReadDirectoryChangesWConfig struct {
FilterFlags      uint32 // FILE_NOTIFY_CHANGE_* flags
BufferSize       uint32
WatchSubtree     bool
CompletionPort   bool
}

// DefaultWindowsConfig returns default Windows watcher configuration
func DefaultWindowsConfig() ReadDirectoryChangesWConfig {
return ReadDirectoryChangesWConfig{
FilterFlags:    0x00000001 | 0x00000002 | 0x00000004, // FILE_NAME | DIR_NAME | ATTRIBUTES
BufferSize:     64 * 1024, // 64KB
WatchSubtree:   true,
CompletionPort: true,
}
}

// EventProcessor processes file system events
type EventProcessor struct {
watcher FileWatcher
events  chan FileEvent
}

// NewEventProcessor creates a new event processor
func NewEventProcessor(watcher FileWatcher) *EventProcessor {
return &EventProcessor{
watcher: watcher,
events:  make(chan FileEvent, 100),
}
}

// Process starts processing events
func (p *EventProcessor) Process(ctx context.Context) {
go p.processLoop(ctx)
}

// processLoop processes events from the watcher
func (p *EventProcessor) processLoop(ctx context.Context) {
for {
select {
case <-ctx.Done():
return
case event, ok := <-p.watcher.Events():
if !ok {
return
}
p.handleEvent(event)
case err, ok := <-p.watcher.Errors():
if !ok {
return
}
p.handleError(err)
}
}
}

// handleEvent handles a file system event
func (p *EventProcessor) handleEvent(event FileEvent) {
// Skip directories
if event.IsDir {
return
}

// Skip if filtered out
if !event.FilterResult.ShouldProcess {
fmt.Printf("Skipping filtered file: %s (reason: %s)\n", 
event.Path, event.FilterResult.Reason)
return
}

// Apply additional business logic
// - Deduplication
// - Event coalescing
// - Priority queuing

fmt.Printf("Processing event: %s %s (mask: %s, depth: %d)\n", 
event.Action, event.Path, event.FilterResult.MaskMatch, event.FilterResult.Depth)

p.events <- event
}

// handleError handles watcher errors
func (p *EventProcessor) handleError(err error) {
fmt.Printf("Watcher error: %v\n", err)
// Implement error recovery logic
}

// Events returns processed events
func (p *EventProcessor) Events() <-chan FileEvent {
return p.events
}
