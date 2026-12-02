package app

import (
"context"
"time"
)

// ConfigLoader loads and validates configuration
type ConfigLoader interface {
Load(path string) (Config, error)
}

// ConfigManager manages configuration snapshots and hot reload
type ConfigManager interface {
Current() ConfigSnapshot
Reload(ctx context.Context) error
Subscribe() <-chan ConfigSnapshot
}

// ConfigSnapshot represents an immutable configuration snapshot
type ConfigSnapshot struct {
Version  uint64
LoadedAt time.Time
Value    Config
}

// Config is the main configuration structure (to be defined in internal/config)
type Config struct {
// Configuration fields will be defined in the config package
}

// FileWatcher monitors directory changes
type FileWatcher interface {
Events() <-chan FileEvent
Errors() <-chan error
Rescan(ctx context.Context) error
Close() error
}

// FileEvent represents a file system change event
type FileEvent struct {
Path     string
Action   FileAction
Size     int64
ModTime  time.Time
}

// FileAction represents the type of file system action
type FileAction string

const (
FileCreated FileAction = "created"
FileModified FileAction = "modified"
FileRenamed  FileAction = "renamed"
FileDeleted  FileAction = "deleted"
)

// Stabilizer ensures files are stable before processing
type Stabilizer interface {
WaitReady(ctx context.Context, path string, delay time.Duration) (FileIdentity, error)
}

// FileIdentity uniquely identifies a file
type FileIdentity struct {
CanonicalPath string
Size          int64
ModTime       time.Time
FileID        uint64
}

// IntegrityVerifier verifies MSSQL backup integrity
type IntegrityVerifier interface {
Verify(ctx context.Context, path string, cfg MSSQLConfig, progress Progress) error
}

// Destination represents a backup destination (SMB or FTP)
type Destination interface {
Name() string
Put(ctx context.Context, object Object, progress Progress) (RemoteObject, error)
Verify(ctx context.Context, object RemoteObject, expected SHA256) error
List(ctx context.Context, dir string) ([]Entry, error)
Delete(ctx context.Context, path string) error
}

// Coordinator coordinates transaction processing
type Coordinator interface {
Process(ctx context.Context, file FileIdentity, cfg ConfigSnapshot) TransactionResult
}

// These types are placeholders and will be properly defined in their respective packages
type MSSQLConfig struct{}
type Progress struct{}
type Object struct{}
type RemoteObject struct{}
type SHA256 [32]byte
type Entry struct{}
type TransactionResult struct{}
