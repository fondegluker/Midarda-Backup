package transaction

import (
"context"
"fmt"
// "path/filepath"
"time"

"midarda-backup/internal/checksum"
"midarda-backup/internal/integrity"
"midarda-backup/internal/stabilize"
"midarda-backup/internal/watcher"
)

// Coordinator coordinates file processing transactions
type Coordinator interface {
// Process processes a file through the complete pipeline
Process(ctx context.Context, file stabilize.FileIdentity) error

// Start starts the coordinator
Start(ctx context.Context) error

// Stop stops the coordinator
Stop() error

// Status returns coordinator status
Status() CoordinatorStatus
}

// CoordinatorStatus represents coordinator status
type CoordinatorStatus struct {
Running      bool
FilesQueued  int
FilesActive  int
FilesDone    int
FilesFailed  int
StartedAt    time.Time
LastActivity time.Time
LastError    string
}

// ProcessingCoordinator implements Coordinator
type ProcessingCoordinator struct {
watcher      watcher.FileWatcher
stabilizer   stabilize.Stabilizer
integrityVerifier integrity.IntegrityVerifier
checksumCalculator checksum.ChecksumCalculator
sidecarManager    checksum.SidecarManager
config       CoordinatorConfig
status       CoordinatorStatus
stopChan     chan struct{}
}

// CoordinatorConfig contains coordinator configuration
type CoordinatorConfig struct {
StabilizationDelay time.Duration
MaxConcurrent      int
QueueSize          int
RetryPolicy        RetryPolicy
MSSQLConfig        integrity.MSSQLConfig
EnableIntegrityCheck bool
EnableChecksum      bool
}

// RetryPolicy defines retry behavior
type RetryPolicy struct {
MaxAttempts  int
InitialDelay time.Duration
MaxDelay     time.Duration
Multiplier   float64
}

// NewProcessingCoordinator creates a new processing coordinator
func NewProcessingCoordinator(
watcher watcher.FileWatcher,
stabilizer stabilize.Stabilizer,
integrityVerifier integrity.IntegrityVerifier,
checksumCalculator checksum.ChecksumCalculator,
sidecarManager checksum.SidecarManager,
config CoordinatorConfig,
) *ProcessingCoordinator {
if config.MaxConcurrent <= 0 {
config.MaxConcurrent = 3
}
if config.QueueSize <= 0 {
config.QueueSize = 100
}
if config.StabilizationDelay == 0 {
config.StabilizationDelay = 5 * time.Second
}
if config.RetryPolicy.MaxAttempts == 0 {
config.RetryPolicy.MaxAttempts = 3
}
if config.RetryPolicy.InitialDelay == 0 {
config.RetryPolicy.InitialDelay = 1 * time.Second
}
if config.RetryPolicy.MaxDelay == 0 {
config.RetryPolicy.MaxDelay = 30 * time.Second
}
if config.RetryPolicy.Multiplier == 0 {
config.RetryPolicy.Multiplier = 2.0
}

return &ProcessingCoordinator{
watcher:            watcher,
stabilizer:         stabilizer,
integrityVerifier:  integrityVerifier,
checksumCalculator: checksumCalculator,
sidecarManager:     sidecarManager,
config:             config,
status: CoordinatorStatus{
StartedAt: time.Now(),
},
stopChan: make(chan struct{}),
}
}

// Start starts the coordinator
func (c *ProcessingCoordinator) Start(ctx context.Context) error {
if c.status.Running {
return fmt.Errorf("coordinator already running")
}

c.status.Running = true
c.status.LastActivity = time.Now()

// Check if MSSQL verification is available if enabled
if c.config.EnableIntegrityCheck && c.config.MSSQLConfig.Enabled {
if !c.integrityVerifier.IsAvailable() {
return fmt.Errorf("MSSQL verification is not available")
}

// Test connection
if err := c.integrityVerifier.TestConnection(ctx, c.config.MSSQLConfig); err != nil {
return fmt.Errorf("MSSQL connection test failed: %w", err)
}
}

// Start watcher
if err := c.watcher.Start(ctx); err != nil {
return fmt.Errorf("failed to start watcher: %w", err)
}

// Start processing loop
go c.processingLoop(ctx)

fmt.Println("Processing coordinator started")
if c.config.EnableIntegrityCheck {
fmt.Println("  ✓ MSSQL integrity verification enabled")
}
if c.config.EnableChecksum {
fmt.Println("  ✓ SHA-256 checksum verification enabled")
}

return nil
}

// Stop stops the coordinator
func (c *ProcessingCoordinator) Stop() error {
if !c.status.Running {
return fmt.Errorf("coordinator not running")
}

close(c.stopChan)
c.status.Running = false

// Stop watcher
if err := c.watcher.Stop(); err != nil {
fmt.Printf("Warning: failed to stop watcher: %v\n", err)
}

fmt.Println("Processing coordinator stopped")
return nil
}

// Status returns coordinator status
func (c *ProcessingCoordinator) Status() CoordinatorStatus {
return c.status
}

// Process processes a file through the complete pipeline
func (c *ProcessingCoordinator) Process(ctx context.Context, file stabilize.FileIdentity) error {
c.status.FilesActive++
defer func() {
c.status.FilesActive--
c.status.LastActivity = time.Now()
}()

fmt.Printf("Processing file: %s\n", file.CanonicalPath)

// Step 1: File is already stabilized by watcher
fmt.Println("  Step 1: File stabilized ✓")

// Step 2: Verify MSSQL integrity (if enabled)
if c.config.EnableIntegrityCheck && c.config.MSSQLConfig.Enabled {
fmt.Println("  Step 2: MSSQL integrity verification...")
if err := c.integrityVerifier.Verify(ctx, file.CanonicalPath, c.config.MSSQLConfig); err != nil {
return fmt.Errorf("MSSQL integrity verification failed: %w", err)
}
fmt.Println("    ✓ MSSQL verification passed")
} else {
fmt.Println("  Step 2: MSSQL verification skipped (disabled)")
}

// Step 3: Compute SHA-256 checksum (if enabled)
var checksum string
var checksumErr error
if c.config.EnableChecksum {
fmt.Println("  Step 3: Computing SHA-256 checksum...")
checksum, checksumErr = c.checksumCalculator.Calculate(ctx, file.CanonicalPath)
if checksumErr != nil {
return fmt.Errorf("checksum calculation failed: %w", checksumErr)
}
fmt.Printf("    ✓ SHA-256: %s\n", checksum)
} else {
fmt.Println("  Step 3: Checksum calculation skipped (disabled)")
}

// Step 4: Create sidecar file (if checksum calculated)
if c.config.EnableChecksum && checksumErr == nil {
fmt.Println("  Step 4: Creating sidecar file...")
if err := c.sidecarManager.Create(ctx, file.CanonicalPath, checksum); err != nil {
return fmt.Errorf("failed to create sidecar file: %w", err)
}
fmt.Println("    ✓ Sidecar file created")
} else {
fmt.Println("  Step 4: Sidecar creation skipped")
}

// Step 5: Deliver to destinations (would be implemented in Phase 5)
fmt.Println("  Step 5: Delivery to destinations...")
fmt.Println("    ⚠ Delivery will be implemented in Phase 5 (SMB/FTP)")

// Step 6: Update rotation (would be implemented in Phase 6)
fmt.Println("  Step 6: Updating rotation...")
fmt.Println("    ⚠ Rotation will be implemented in Phase 6")

c.status.FilesDone++
fmt.Printf("✓ File processed successfully: %s\n", file.CanonicalPath)

return nil
}

// processingLoop is the main processing loop
func (c *ProcessingCoordinator) processingLoop(ctx context.Context) {
// Worker pool for concurrent processing
workerPool := make(chan struct{}, c.config.MaxConcurrent)

for {
select {
case <-ctx.Done():
return
case <-c.stopChan:
return
case event, ok := <-c.watcher.Events():
if !ok {
return
}
c.handleEvent(ctx, event, workerPool)
case err, ok := <-c.watcher.Errors():
if !ok {
return
}
c.handleError(err)
}
}
}

// handleEvent handles a file system event
func (c *ProcessingCoordinator) handleEvent(ctx context.Context, event watcher.FileEvent, workerPool chan struct{}) {
// Skip directories
if event.IsDir {
return
}

// Skip non-creation events for now
if event.Action != watcher.FileCreated {
return
}

// Skip if filtered out by watcher
if !event.FilterResult.ShouldProcess {
fmt.Printf("Skipping filtered file: %s (reason: %s)\n", 
event.Path, event.FilterResult.Reason)
return
}

c.status.FilesQueued++

// Process in goroutine with worker pool
go func() {
workerPool <- struct{}{}
defer func() { <-workerPool }()

// Stabilize file
identity, err := c.stabilizer.WaitReady(ctx, event.Path, c.config.StabilizationDelay)
if err != nil {
fmt.Printf("Failed to stabilize file %s: %v\n", event.Path, err)
c.status.FilesFailed++
c.status.LastError = err.Error()
return
}

// Process file with retry
for attempt := 1; attempt <= c.config.RetryPolicy.MaxAttempts; attempt++ {
err = c.Process(ctx, identity)
if err == nil {
break // Success
}

if attempt < c.config.RetryPolicy.MaxAttempts {
delay := c.calculateRetryDelay(attempt)
fmt.Printf("Processing failed for %s (attempt %d/%d), retrying in %v: %v\n",
event.Path, attempt, c.config.RetryPolicy.MaxAttempts, delay, err)

select {
case <-ctx.Done():
return
case <-time.After(delay):
continue
}
}
}

if err != nil {
fmt.Printf("Failed to process file %s after %d attempts: %v\n",
event.Path, c.config.RetryPolicy.MaxAttempts, err)
c.status.FilesFailed++
c.status.LastError = err.Error()
}
}()
}

// handleError handles watcher errors
func (c *ProcessingCoordinator) handleError(err error) {
fmt.Printf("Coordinator error: %v\n", err)
c.status.LastError = err.Error()
// Implement error recovery logic
}

// calculateRetryDelay calculates exponential backoff delay
func (c *ProcessingCoordinator) calculateRetryDelay(attempt int) time.Duration {
delay := float64(c.config.RetryPolicy.InitialDelay) * 
(c.config.RetryPolicy.Multiplier * float64(attempt-1))

if delay > float64(c.config.RetryPolicy.MaxDelay) {
delay = float64(c.config.RetryPolicy.MaxDelay)
}

return time.Duration(delay)
}

// Pipeline represents the complete processing pipeline
type Pipeline struct {
coordinator Coordinator
config      PipelineConfig
}

// PipelineConfig contains pipeline configuration
type PipelineConfig struct {
WatchPath          string
WatchDepth         int
FileMasks          []string
StabilizationDelay time.Duration
MaxConcurrent      int
EnableMSSQLCheck   bool
MSSQLInstance      string
MSSQLAuth          string
EnableChecksum     bool
}

// NewPipeline creates a new processing pipeline
func NewPipeline(config PipelineConfig) *Pipeline {
// Create watcher
watcherConfig := watcher.WatcherConfig{
WatchPath:    config.WatchPath,
WatchDepth:   config.WatchDepth,
FileMasks:    config.FileMasks,
PollInterval: 1 * time.Second,
BufferSize:   100,
}

watcher := watcher.NewDirectoryWatcher(watcherConfig)

// Create stabilizer
stabilizerConfig := stabilize.StabilizerConfig{
DefaultDelay:  config.StabilizationDelay,
MaxRetries:    3,
RetryInterval: 1 * time.Second,
CheckInterval: 100 * time.Millisecond,
}

stabilizer := stabilize.NewFileStabilizer(stabilizerConfig)

// Create MSSQL verifier if enabled
var integrityVerifier integrity.IntegrityVerifier
if config.EnableMSSQLCheck {
mssqlConfig := integrity.MSSQLConfig{
Enabled:  true,
Instance: config.MSSQLInstance,
Auth:     config.MSSQLAuth,
Timeout:  5 * time.Minute,
}
integrityVerifier = integrity.NewMSSQLVerifier(mssqlConfig)
} else {
integrityVerifier = integrity.NewMockVerifier(true)
}

// Create checksum calculator
checksumCalculator := checksum.NewSHA256Calculator()
sidecarManager := checksum.NewSidecarFileManager()

// Create coordinator
coordinatorConfig := CoordinatorConfig{
StabilizationDelay: config.StabilizationDelay,
MaxConcurrent:      config.MaxConcurrent,
QueueSize:          100,
RetryPolicy: RetryPolicy{
MaxAttempts:  3,
InitialDelay: 1 * time.Second,
MaxDelay:     30 * time.Second,
Multiplier:   2.0,
},
MSSQLConfig: integrity.MSSQLConfig{
Enabled:  config.EnableMSSQLCheck,
Instance: config.MSSQLInstance,
Auth:     config.MSSQLAuth,
},
EnableIntegrityCheck: config.EnableMSSQLCheck,
EnableChecksum:       config.EnableChecksum,
}

coordinator := NewProcessingCoordinator(
watcher,
stabilizer,
integrityVerifier,
checksumCalculator,
sidecarManager,
coordinatorConfig,
)

return &Pipeline{
coordinator: coordinator,
config:      config,
}
}

// Start starts the pipeline
func (p *Pipeline) Start(ctx context.Context) error {
fmt.Printf("Starting pipeline for: %s\n", p.config.WatchPath)
fmt.Printf("  Depth: %d\n", p.config.WatchDepth)
fmt.Printf("  Masks: %v\n", p.config.FileMasks)
fmt.Printf("  Max concurrent: %d\n", p.config.MaxConcurrent)
fmt.Printf("  MSSQL check: %v\n", p.config.EnableMSSQLCheck)
fmt.Printf("  Checksum: %v\n", p.config.EnableChecksum)

return p.coordinator.Start(ctx)
}

// Stop stops the pipeline
func (p *Pipeline) Stop() error {
return p.coordinator.Stop()
}

// Status returns pipeline status
func (p *Pipeline) Status() CoordinatorStatus {
return p.coordinator.Status()
}

// ProcessFile processes a single file (for manual triggering)
func (p *Pipeline) ProcessFile(ctx context.Context, filePath string) error {
// Create mock identity for the file
identity := stabilize.FileIdentity{
CanonicalPath: filePath,
Size:          0, // Would be filled from file stats
ModTime:       time.Now(),
FileID:        0,
}

// Get coordinator and process
if co, ok := p.coordinator.(*ProcessingCoordinator); ok {
return co.Process(ctx, identity)
}

return fmt.Errorf("cannot process file: invalid coordinator type")
}
