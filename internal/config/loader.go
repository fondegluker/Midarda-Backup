package config

import (
"fmt"
"os"
"path/filepath"
"time"

"github.com/BurntSushi/toml"
)

// Loader handles loading and validating configuration
type Loader struct{}

// Load loads and validates configuration from a TOML file
func (l *Loader) Load(path string) (*Config, error) {
// Read file
data, err := os.ReadFile(path)
if err != nil {
return nil, fmt.Errorf("failed to read config file: %w", err)
}

// Parse TOML
var cfg Config
metadata, err := toml.Decode(string(data), &cfg)
if err != nil {
return nil, fmt.Errorf("failed to parse TOML: %w", err)
}

// Check for unknown keys (strict validation)
if undecoded := metadata.Undecoded(); len(undecoded) > 0 {
return nil, fmt.Errorf("unknown configuration keys: %v", undecoded)
}

// Apply defaults
l.applyDefaults(&cfg)

// Validate
if err := l.validate(&cfg); err != nil {
return nil, fmt.Errorf("configuration validation failed: %w", err)
}

return &cfg, nil
}

// applyDefaults applies default values to configuration
func (l *Loader) applyDefaults(cfg *Config) {
// General defaults
if cfg.General.WatchDepth == 0 {
cfg.General.WatchDepth = 3 // root + 2 levels
}
if cfg.General.StabilizationDelay == 0 {
cfg.General.StabilizationDelay = 5 * time.Second
}
if cfg.General.LogLevel == "" {
cfg.General.LogLevel = "INFO"
}

// Retry defaults
if cfg.Retry.MaxAttempts == 0 {
cfg.Retry.MaxAttempts = 1
}
if cfg.Retry.InitialInterval == 0 {
cfg.Retry.InitialInterval = 5 * time.Second
}
if cfg.Retry.MaxInterval == 0 {
cfg.Retry.MaxInterval = 300 * time.Second
}
if cfg.Retry.Multiplier == 0 {
cfg.Retry.Multiplier = 2.0
}

// Timeout defaults
if cfg.Timeouts.SMBOperation == 0 {
cfg.Timeouts.SMBOperation = 300 * time.Second
}
if cfg.Timeouts.FTPOperation == 0 {
cfg.Timeouts.FTPOperation = 300 * time.Second
}
if cfg.Timeouts.MSSQLOperation == 0 {
cfg.Timeouts.MSSQLOperation = 300 * time.Second
}
if cfg.Timeouts.Progress == 0 {
cfg.Timeouts.Progress = 60 * time.Second
}
if cfg.Timeouts.Shutdown == 0 {
cfg.Timeouts.Shutdown = 30 * time.Second
}

// Watchdog defaults
if cfg.Watchdog.HeartbeatInterval == 0 {
cfg.Watchdog.HeartbeatInterval = 5 * time.Second
}
if cfg.Watchdog.Timeout == 0 {
cfg.Watchdog.Timeout = 120 * time.Second
}

// Health defaults
if cfg.Health.Port == 0 {
cfg.Health.Port = 91873
}
}

// validate validates the configuration
func (l *Loader) validate(cfg *Config) error {
// Validate watch path
if cfg.General.WatchPath == "" {
return fmt.Errorf("watch_path is required")
}
if !filepath.IsAbs(cfg.General.WatchPath) {
return fmt.Errorf("watch_path must be an absolute path")
}

// Validate watch depth
if cfg.General.WatchDepth < 1 || cfg.General.WatchDepth > 3 {
return fmt.Errorf("watch_depth must be between 1 and 3")
}

// Validate file masks
if len(cfg.General.FileMasks) == 0 {
return fmt.Errorf("at least one file_mask is required")
}

// Validate at least one destination is enabled
if !cfg.SMB.Enabled && !cfg.FTP.Enabled {
return fmt.Errorf("at least one destination (SMB or FTP) must be enabled")
}

// Validate SMB path if enabled
if cfg.SMB.Enabled {
if cfg.SMB.Path == "" {
return fmt.Errorf("smb.path is required when smb.enabled is true")
}
// Basic UNC path validation
if len(cfg.SMB.Path) < 3 || cfg.SMB.Path[0:2] != "\\\\" {
return fmt.Errorf("smb.path must be a UNC path (starting with \\\\)")
}
}

// Validate FTP URL if enabled
if cfg.FTP.Enabled {
if cfg.FTP.URL == "" {
return fmt.Errorf("ftp.url is required when ftp.enabled is true")
}
}

// Validate retention values
if cfg.Rotation.LocalKeep < 0 {
return fmt.Errorf("local_keep cannot be negative")
}
if cfg.Rotation.RemoteKeep < 0 {
return fmt.Errorf("remote_keep cannot be negative")
}

// Validate retry configuration
if cfg.Retry.MaxAttempts < 1 {
return fmt.Errorf("max_attempts must be at least 1")
}
if cfg.Retry.InitialInterval <= 0 {
return fmt.Errorf("initial_interval must be positive")
}
if cfg.Retry.MaxInterval < cfg.Retry.InitialInterval {
return fmt.Errorf("max_interval must be >= initial_interval")
}
if cfg.Retry.Multiplier < 1 {
return fmt.Errorf("multiplier must be >= 1")
}

// Validate timeout configuration
if cfg.Timeouts.Progress <= 0 {
return fmt.Errorf("progress timeout must be positive")
}
if cfg.Timeouts.Progress > cfg.Timeouts.SMBOperation && cfg.SMB.Enabled {
return fmt.Errorf("progress timeout must be <= smb_operation timeout")
}
if cfg.Timeouts.Progress > cfg.Timeouts.FTPOperation && cfg.FTP.Enabled {
return fmt.Errorf("progress timeout must be <= ftp_operation timeout")
}
if cfg.Timeouts.Progress > cfg.Timeouts.MSSQLOperation && cfg.MSSQL.Enabled {
return fmt.Errorf("progress timeout must be <= mssql_operation timeout")
}

// Validate health port
if cfg.Health.Port < 1 || cfg.Health.Port > 65535 {
return fmt.Errorf("health.port must be between 1 and 65535")
}

// Validate MSSQL configuration if enabled
if cfg.MSSQL.Enabled {
if cfg.MSSQL.Instance == "" {
return fmt.Errorf("mssql_integrity_check.instance is required when enabled")
}
if cfg.MSSQL.Auth != "windows" && cfg.MSSQL.Auth != "sql" {
return fmt.Errorf("mssql_integrity_check.auth must be 'windows' or 'sql'")
}
if cfg.MSSQL.Auth == "sql" {
if cfg.MSSQL.Username == "" {
return fmt.Errorf("mssql_integrity_check.username is required for sql auth")
}
if cfg.MSSQL.Password == "" {
return fmt.Errorf("mssql_integrity_check.password is required for sql auth")
}
}
}

// Validate email configuration if enabled
if cfg.Email.Enabled {
if cfg.Email.SMTPHost == "" {
return fmt.Errorf("smtp_host is required when email.enabled is true")
}
if cfg.Email.SMTPPort < 1 || cfg.Email.SMTPPort > 65535 {
return fmt.Errorf("smtp_port must be between 1 and 65535")
}
if cfg.Email.From == "" {
return fmt.Errorf("from is required when email.enabled is true")
}
if len(cfg.Email.To) == 0 {
return fmt.Errorf("at least one recipient is required when email.enabled is true")
}
}

return nil
}
