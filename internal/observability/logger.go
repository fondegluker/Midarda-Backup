package observability

import (
"fmt"
"os"
"path/filepath"
"sync"
"time"
)

// LogLevel represents the severity level of a log message
type LogLevel string

const (
LevelDebug LogLevel = "DEBUG"
LevelInfo  LogLevel = "INFO"
LevelWarn  LogLevel = "WARN"
LevelError LogLevel = "ERROR"
)

// Logger is the main logging interface
type Logger interface {
Debug(msg string, fields ...Field)
Info(msg string, fields ...Field)
Warn(msg string, fields ...Field)
Error(msg string, fields ...Field)
With(fields ...Field) Logger
}

// Field represents a key-value pair in structured logging
type Field struct {
Key   string
Value interface{}
}

// TextLogger implements Logger with text output and rotation
type TextLogger struct {
mu           sync.Mutex
level        LogLevel
outputPath   string
maxSize      int64
maxArchives  int
currentFile  *os.File
currentSize  int64
redactFields []string // Fields to redact (passwords, tokens, etc.)
}

// NewTextLogger creates a new text logger with rotation
func NewTextLogger(outputPath string, level LogLevel, maxSize int64, maxArchives int) (*TextLogger, error) {
// Create directory if it doesn't exist
dir := filepath.Dir(outputPath)
if err := os.MkdirAll(dir, 0755); err != nil {
return nil, fmt.Errorf("failed to create log directory: %w", err)
}

logger := &TextLogger{
level:       level,
outputPath:  outputPath,
maxSize:     maxSize,
maxArchives: maxArchives,
redactFields: []string{
"password",
"token",
"secret",
"credential",
"connection_string",
},
}

// Open or create log file
if err := logger.openCurrentFile(); err != nil {
return nil, err
}

return logger, nil
}

// openCurrentFile opens or creates the current log file
func (l *TextLogger) openCurrentFile() error {
file, err := os.OpenFile(l.outputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
if err != nil {
return fmt.Errorf("failed to open log file: %w", err)
}

// Get current file size
info, err := file.Stat()
if err != nil {
file.Close()
return fmt.Errorf("failed to stat log file: %w", err)
}

l.currentFile = file
l.currentSize = info.Size()

// Check if we need to rotate immediately
if l.currentSize >= l.maxSize {
if err := l.rotate(); err != nil {
return fmt.Errorf("failed to rotate log file on open: %w", err)
}
}

return nil
}

// rotate performs log rotation
func (l *TextLogger) rotate() error {
// Close current file
if l.currentFile != nil {
l.currentFile.Close()
l.currentFile = nil
}

// Rotate archive files
for i := l.maxArchives - 1; i >= 0; i-- {
src := l.archivePath(i)
dst := l.archivePath(i + 1)

if _, err := os.Stat(src); err == nil {
// Move src to dst
if err := os.Rename(src, dst); err != nil {
return fmt.Errorf("failed to rotate archive %d: %w", i, err)
}
}
}

// Rename current log to archive.0
archive0 := l.archivePath(0)
if _, err := os.Stat(l.outputPath); err == nil {
if err := os.Rename(l.outputPath, archive0); err != nil {
return fmt.Errorf("failed to rename current log to archive: %w", err)
}
}

// Remove any archives beyond maxArchives
for i := l.maxArchives; ; i++ {
path := l.archivePath(i)
if _, err := os.Stat(path); err != nil {
break // No more archives
}
if err := os.Remove(path); err != nil {
return fmt.Errorf("failed to remove old archive %d: %w", i, err)
}
}

// Open new log file
return l.openCurrentFile()
}

// archivePath returns the path for an archive with given index
func (l *TextLogger) archivePath(index int) string {
if index == 0 {
return l.outputPath + ".1"
}
return fmt.Sprintf("%s.%d", l.outputPath, index+1)
}

// log writes a log message with the given level
func (l *TextLogger) log(level LogLevel, msg string, fields []Field) {
// Check log level
if !l.shouldLog(level) {
return
}

l.mu.Lock()
defer l.mu.Unlock()

// Format message
timestamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
levelStr := string(level)
formattedMsg := fmt.Sprintf("%s [%s] %s", timestamp, levelStr, msg)

// Add fields if any
if len(fields) > 0 {
for _, field := range fields {
// Redact sensitive fields
value := field.Value
for _, redactField := range l.redactFields {
if field.Key == redactField {
value = "[REDACTED]"
break
}
}
formattedMsg += fmt.Sprintf(" %s=%v", field.Key, value)
}
}
formattedMsg += "\n"

// Write to file
bytesWritten, err := l.currentFile.Write([]byte(formattedMsg))
if err != nil {
// Try to log to stderr as fallback
fmt.Fprintf(os.Stderr, "Failed to write to log file: %v\n", err)
return
}

l.currentSize += int64(bytesWritten)

// Rotate if needed
if l.currentSize >= l.maxSize {
if err := l.rotate(); err != nil {
fmt.Fprintf(os.Stderr, "Failed to rotate log file: %v\n", err)
}
}
}

// shouldLog returns true if the given level should be logged
func (l *TextLogger) shouldLog(level LogLevel) bool {
levelPriority := map[LogLevel]int{
LevelDebug: 0,
LevelInfo:  1,
LevelWarn:  2,
LevelError: 3,
}

minPriority := levelPriority[l.level]
currentPriority := levelPriority[level]

return currentPriority >= minPriority
}

// Debug logs a debug message
func (l *TextLogger) Debug(msg string, fields ...Field) {
l.log(LevelDebug, msg, fields)
}

// Info logs an info message
func (l *TextLogger) Info(msg string, fields ...Field) {
l.log(LevelInfo, msg, fields)
}

// Warn logs a warning message
func (l *TextLogger) Warn(msg string, fields ...Field) {
l.log(LevelWarn, msg, fields)
}

// Error logs an error message
func (l *TextLogger) Error(msg string, fields ...Field) {
l.log(LevelError, msg, fields)
}

// With returns a new logger with additional fields
func (l *TextLogger) With(fields ...Field) Logger {
// For simplicity, return the same logger
// In a more advanced implementation, we would create a wrapper
return l
}

// Close closes the logger and its underlying file
func (l *TextLogger) Close() error {
l.mu.Lock()
defer l.mu.Unlock()

if l.currentFile != nil {
return l.currentFile.Close()
}
return nil
}

