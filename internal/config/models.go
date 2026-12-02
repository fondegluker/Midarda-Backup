package config

import (
"time"
)

// Config represents the main application configuration
type Config struct {
General        GeneralConfig        `toml:"general"`
ServiceAccount ServiceAccountConfig `toml:"service_account"`
SMB            SMBConfig            `toml:"smb"`
FTP            FTPConfig            `toml:"ftp"`
MSSQL          MSSQLConfig          `toml:"mssql_integrity_check"`
Rotation       RotationConfig       `toml:"rotation"`
Retry          RetryConfig          `toml:"retry"`
Timeouts       TimeoutConfig        `toml:"timeouts"`
Watchdog       WatchdogConfig       `toml:"watchdog"`
Health         HealthConfig         `toml:"health"`
Email          EmailConfig          `toml:"email"`
}

// GeneralConfig contains general application settings
type GeneralConfig struct {
WatchPath           string        `toml:"watch_path"`
WatchDepth          int           `toml:"watch_depth"`
FileMasks           []string      `toml:"file_mask"`
StabilizationDelay  time.Duration `toml:"stabilization_delay"`
LogLevel            string        `toml:"log_level"`
}

// ServiceAccountConfig contains service account settings
type ServiceAccountConfig struct {
Username string `toml:"username"`
Password string `toml:"password"` // Secret type to be implemented
}

// SMBConfig contains SMB destination settings
type SMBConfig struct {
Enabled         bool   `toml:"enabled"`
Path            string `toml:"path"`
VerifyAfterCopy bool   `toml:"verify_after_copy"`
}

// FTPConfig contains FTP/FTPS destination settings
type FTPConfig struct {
Enabled  bool   `toml:"enabled"`
URL      string `toml:"url"`
TLS      bool   `toml:"tls"`
Username string `toml:"username"`
Password string `toml:"password"` // Secret type
}

// MSSQLConfig contains MSSQL verification settings
type MSSQLConfig struct {
Enabled  bool   `toml:"enabled"`
Instance string `toml:"instance"`
Auth     string `toml:"auth"` // "windows" or "sql"
Username string `toml:"username"`
Password string `toml:"password"` // Secret type
}

// RotationConfig contains file rotation settings
type RotationConfig struct {
LocalKeep  int `toml:"local_keep"`
RemoteKeep int `toml:"remote_keep"`
}

// RetryConfig contains retry policy settings
type RetryConfig struct {
MaxAttempts     int           `toml:"max_attempts"`
InitialInterval time.Duration `toml:"initial_interval"`
MaxInterval     time.Duration `toml:"max_interval"`
Multiplier      float64       `toml:"multiplier"`
}

// TimeoutConfig contains timeout settings
type TimeoutConfig struct {
SMBOperation    time.Duration `toml:"smb_operation"`
FTPOperation    time.Duration `toml:"ftp_operation"`
MSSQLOperation  time.Duration `toml:"mssql_operation"`
Progress        time.Duration `toml:"progress"`
Shutdown        time.Duration `toml:"shutdown"`
}

// WatchdogConfig contains watchdog settings
type WatchdogConfig struct {
HeartbeatInterval time.Duration `toml:"heartbeat_interval"`
Timeout           time.Duration `toml:"timeout"`
}

// HealthConfig contains health API settings
type HealthConfig struct {
Port          int    `toml:"port"`
AllowedSubnet string `toml:"allowed_subnet"`
}

// EmailConfig contains email notification settings
type EmailConfig struct {
Enabled      bool     `toml:"enabled"`
SMTPHost     string   `toml:"smtp_host"`
SMTPPort     int      `toml:"smtp_port"`
SMTPTLS      bool     `toml:"smtp_tls"`
SMTPUsername string   `toml:"smtp_username"`
SMTPPassword string   `toml:"smtp_password"` // Secret type
From         string   `toml:"from"`
To           []string `toml:"to"`
}
