package installer

import (
"bufio"
"fmt"
"os"
"path/filepath"
"strings"
)

// ConfigWizard handles interactive configuration
type ConfigWizard struct {
configPath string
serviceUser string
}

// NewConfigWizard creates a new configuration wizard
func NewConfigWizard(configPath, serviceUser string) *ConfigWizard {
return &ConfigWizard{
configPath:  configPath,
serviceUser: serviceUser,
}
}

// Run runs the interactive configuration wizard
func (w *ConfigWizard) Run() error {
fmt.Println("=== Midarda-Backup Configuration Wizard ===")
fmt.Println()

config := w.CollectConfiguration()

// Validate configuration
if err := w.ValidateConfiguration(config); err != nil {
return fmt.Errorf("configuration validation failed: %w", err)
}

// Generate configuration file
if err := w.GenerateConfigFile(config); err != nil {
return fmt.Errorf("failed to generate config file: %w", err)
}

// Test access
if err := w.TestAccess(config); err != nil {
return fmt.Errorf("access test failed: %w", err)
}

fmt.Println("✓ Configuration completed successfully")
return nil
}

// ConfigData holds wizard configuration data
type ConfigData struct {
WatchPath       string
FileMasks       []string
SMBEnabled      bool
SMBPath         string
FTPEnabled      bool
FTPURL          string
FTPUsername     string
FTPPassword     string
MSSQLEnabled    bool
MSSQLInstance   string
MSSQLAuth       string
MSSQLUsername   string
MSSQLPassword   string
EmailEnabled    bool
SMTPHost        string
SMTPPort        int
FromEmail       string
ToEmails        []string
}

// CollectConfiguration collects configuration interactively
func (w *ConfigWizard) CollectConfiguration() ConfigData {
var config ConfigData

fmt.Println("1. Source Configuration")
fmt.Println("======================")
config.WatchPath = w.promptWithDefault("Backup source directory", "C:\\BackupSource")
config.FileMasks = w.promptMulti("File masks (comma-separated)", []string{"*.bak", "*.trn"})

fmt.Println()
fmt.Println("2. Destination Configuration")
fmt.Println("============================")
config.SMBEnabled = w.promptYesNo("Enable SMB destination?", true)
if config.SMBEnabled {
config.SMBPath = w.prompt("SMB UNC path (e.g., \\\\server\\share\\backups)")
}

config.FTPEnabled = w.promptYesNo("Enable FTP/FTPS destination?", false)
if config.FTPEnabled {
config.FTPURL = w.prompt("FTP URL (e.g., ftp://backup.server.com)")
config.FTPUsername = w.prompt("FTP username")
config.FTPPassword = w.promptPassword("FTP password")
}

// At least one destination must be enabled
if !config.SMBEnabled && !config.FTPEnabled {
fmt.Println("Warning: At least one destination must be enabled. Enabling SMB.")
config.SMBEnabled = true
config.SMBPath = "\\\\localhost\\backups"
}

fmt.Println()
fmt.Println("3. MSSQL Integrity Check")
fmt.Println("========================")
config.MSSQLEnabled = w.promptYesNo("Enable MSSQL backup integrity verification?", true)
if config.MSSQLEnabled {
config.MSSQLInstance = w.prompt("MSSQL instance (e.g., localhost)")
config.MSSQLAuth = w.promptChoice("Authentication type", []string{"windows", "sql"}, "windows")
if config.MSSQLAuth == "sql" {
config.MSSQLUsername = w.prompt("MSSQL username")
config.MSSQLPassword = w.promptPassword("MSSQL password")
}
}

fmt.Println()
fmt.Println("4. Email Notifications")
fmt.Println("======================")
config.EmailEnabled = w.promptYesNo("Enable email notifications?", true)
if config.EmailEnabled {
config.SMTPHost = w.prompt("SMTP server hostname")
config.SMTPPort = w.promptInt("SMTP port", 25)
config.FromEmail = w.prompt("From email address")
toStr := w.prompt("To email addresses (comma-separated)")
config.ToEmails = strings.Split(toStr, ",")
for i := range config.ToEmails {
config.ToEmails[i] = strings.TrimSpace(config.ToEmails[i])
}
}

return config
}

// ValidateConfiguration validates the collected configuration
func (w *ConfigWizard) ValidateConfiguration(config ConfigData) error {
fmt.Println()
fmt.Println("Validating configuration...")

// Validate watch path
if config.WatchPath == "" {
return fmt.Errorf("watch path is required")
}

// Validate file masks
if len(config.FileMasks) == 0 {
return fmt.Errorf("at least one file mask is required")
}

// Validate destinations
if config.SMBEnabled && config.SMBPath == "" {
return fmt.Errorf("SMB path is required when SMB is enabled")
}

if config.FTPEnabled && config.FTPURL == "" {
return fmt.Errorf("FTP URL is required when FTP is enabled")
}

// Validate MSSQL configuration
if config.MSSQLEnabled && config.MSSQLInstance == "" {
return fmt.Errorf("MSSQL instance is required when MSSQL verification is enabled")
}

if config.MSSQLEnabled && config.MSSQLAuth == "sql" {
if config.MSSQLUsername == "" || config.MSSQLPassword == "" {
return fmt.Errorf("MSSQL username and password are required for SQL authentication")
}
}

// Validate email configuration
if config.EmailEnabled {
if config.SMTPHost == "" {
return fmt.Errorf("SMTP host is required when email is enabled")
}
if config.FromEmail == "" {
return fmt.Errorf("from email is required when email is enabled")
}
if len(config.ToEmails) == 0 {
return fmt.Errorf("at least one recipient is required when email is enabled")
}
}

fmt.Println("✓ Configuration validation passed")
return nil
}

// GenerateConfigFile generates the TOML configuration file
func (w *ConfigWizard) GenerateConfigFile(config ConfigData) error {
fmt.Println()
fmt.Println("Generating configuration file...")

tomlConfig := w.buildTOMLConfig(config)

// Write configuration file
if err := os.WriteFile(w.configPath, []byte(tomlConfig), 0644); err != nil {
return fmt.Errorf("failed to write config file: %w", err)
}

fmt.Printf("✓ Configuration file created: %s\n", w.configPath)
return nil
}

// buildTOMLConfig builds TOML configuration string
func (w *ConfigWizard) buildTOMLConfig(config ConfigData) string {
var sb strings.Builder

sb.WriteString("# Midarda-Backup Configuration\n")
sb.WriteString("# Generated by configuration wizard\n\n")

// General section
sb.WriteString("[general]\n")
sb.WriteString(fmt.Sprintf("watch_path = \"%s\"\n", config.WatchPath))
sb.WriteString("watch_depth = 3\n")
sb.WriteString(fmt.Sprintf("file_mask = [\"%s\"]\n", strings.Join(config.FileMasks, "\", \"")))
sb.WriteString("log_level = \"INFO\"\n")
sb.WriteString("stabilization_delay = \"5s\"\n\n")

// Service account
sb.WriteString("[service_account]\n")
sb.WriteString(fmt.Sprintf("username = \"%s\"\n", w.serviceUser))
sb.WriteString("password = \"REPLACE_WITH_ACTUAL_PASSWORD\"\n\n")

// SMB
sb.WriteString("[smb]\n")
sb.WriteString(fmt.Sprintf("enabled = %v\n", config.SMBEnabled))
if config.SMBEnabled {
sb.WriteString(fmt.Sprintf("path = \"%s\"\n", config.SMBPath))
sb.WriteString("verify_after_copy = true\n")
}
sb.WriteString("\n")

// FTP
sb.WriteString("[ftp]\n")
sb.WriteString(fmt.Sprintf("enabled = %v\n", config.FTPEnabled))
if config.FTPEnabled {
sb.WriteString(fmt.Sprintf("url = \"%s\"\n", config.FTPURL))
sb.WriteString("tls = false\n")
sb.WriteString(fmt.Sprintf("username = \"%s\"\n", config.FTPUsername))
sb.WriteString(fmt.Sprintf("password = \"%s\"\n", config.FTPPassword))
}
sb.WriteString("\n")

// MSSQL
sb.WriteString("[mssql_integrity_check]\n")
sb.WriteString(fmt.Sprintf("enabled = %v\n", config.MSSQLEnabled))
if config.MSSQLEnabled {
sb.WriteString(fmt.Sprintf("instance = \"%s\"\n", config.MSSQLInstance))
sb.WriteString(fmt.Sprintf("auth = \"%s\"\n", config.MSSQLAuth))
if config.MSSQLAuth == "sql" {
sb.WriteString(fmt.Sprintf("username = \"%s\"\n", config.MSSQLUsername))
sb.WriteString(fmt.Sprintf("password = \"%s\"\n", config.MSSQLPassword))
}
}
sb.WriteString("\n")

// Rotation
sb.WriteString("[rotation]\n")
sb.WriteString("local_keep = 10\n")
sb.WriteString("remote_keep = 30\n\n")

// Retry
sb.WriteString("[retry]\n")
sb.WriteString("max_attempts = 3\n")
sb.WriteString("initial_interval = \"5s\"\n")
sb.WriteString("max_interval = \"300s\"\n")
sb.WriteString("multiplier = 2.0\n\n")

// Timeouts
sb.WriteString("[timeouts]\n")
sb.WriteString("smb_operation = \"300s\"\n")
sb.WriteString("ftp_operation = \"300s\"\n")
sb.WriteString("mssql_operation = \"300s\"\n")
sb.WriteString("progress = \"60s\"\n")
sb.WriteString("shutdown = \"30s\"\n\n")

// Watchdog
sb.WriteString("[watchdog]\n")
sb.WriteString("heartbeat_interval = \"5s\"\n")
sb.WriteString("timeout = \"120s\"\n\n")

// Health
sb.WriteString("[health]\n")
sb.WriteString("port = 91873\n")
sb.WriteString("allowed_subnet = \"127.0.0.1/32\"\n\n")

// Email
sb.WriteString("[email]\n")
sb.WriteString(fmt.Sprintf("enabled = %v\n", config.EmailEnabled))
if config.EmailEnabled {
sb.WriteString(fmt.Sprintf("smtp_host = \"%s\"\n", config.SMTPHost))
sb.WriteString(fmt.Sprintf("smtp_port = %d\n", config.SMTPPort))
sb.WriteString("smtp_tls = false\n")
sb.WriteString(fmt.Sprintf("from = \"%s\"\n", config.FromEmail))
sb.WriteString(fmt.Sprintf("to = [\"%s\"]\n", strings.Join(config.ToEmails, "\", \"")))
}

return sb.String()
}

// TestAccess tests access to configured resources
func (w *ConfigWizard) TestAccess(config ConfigData) error {
fmt.Println()
fmt.Println("Testing access to configured resources...")

// Test source directory access
fmt.Println("1. Testing source directory access...")
if err := w.testDirectoryAccess(config.WatchPath); err != nil {
return fmt.Errorf("source directory access failed: %w", err)
}
fmt.Println("   ✓ Source directory accessible")

// Test SMB access if enabled
if config.SMBEnabled {
fmt.Println("2. Testing SMB destination access...")
fmt.Println("   ⚠ SMB access test would be performed here")
// In real implementation: create, read, delete test file
}

// Test FTP access if enabled
if config.FTPEnabled {
fmt.Println("3. Testing FTP destination access...")
fmt.Println("   ⚠ FTP access test would be performed here")
}

// Test MSSQL access if enabled
if config.MSSQLEnabled {
fmt.Println("4. Testing MSSQL connectivity...")
fmt.Println("   ⚠ MSSQL connectivity test would be performed here")
}

fmt.Println("✓ All access tests completed")
return nil
}

// testDirectoryAccess tests directory access by creating/reading/deleting a test file
func (w *ConfigWizard) testDirectoryAccess(path string) error {
// Create directory if it doesn't exist
if err := os.MkdirAll(path, 0755); err != nil {
return fmt.Errorf("failed to create directory: %w", err)
}

// Create test file
testFile := filepath.Join(path, ".midarda-test.txt")
testContent := "Midarda-Backup access test file - can be deleted"

if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
return fmt.Errorf("failed to create test file: %w", err)
}

// Read test file
content, err := os.ReadFile(testFile)
if err != nil {
return fmt.Errorf("failed to read test file: %w", err)
}

if string(content) != testContent {
return fmt.Errorf("test file content mismatch")
}

// Delete test file
if err := os.Remove(testFile); err != nil {
return fmt.Errorf("failed to delete test file: %w", err)
}

return nil
}

// Helper methods for interactive prompts
func (w *ConfigWizard) prompt(question string) string {
reader := bufio.NewReader(os.Stdin)
fmt.Printf("%s: ", question)
text, _ := reader.ReadString('\n')
return strings.TrimSpace(text)
}

func (w *ConfigWizard) promptWithDefault(question, defaultValue string) string {
response := w.prompt(fmt.Sprintf("%s [%s]", question, defaultValue))
if response == "" {
return defaultValue
}
return response
}

func (w *ConfigWizard) promptYesNo(question string, defaultYes bool) bool {
defaultStr := "y/N"
if defaultYes {
defaultStr = "Y/n"
}

response := w.prompt(fmt.Sprintf("%s [%s]", question, defaultStr))
response = strings.ToLower(response)

if response == "" {
return defaultYes
}

return response == "y" || response == "yes"
}

func (w *ConfigWizard) promptMulti(question string, defaults []string) []string {
defaultStr := strings.Join(defaults, ", ")
response := w.promptWithDefault(question, defaultStr)

if response == "" {
return defaults
}

items := strings.Split(response, ",")
for i := range items {
items[i] = strings.TrimSpace(items[i])
}
return items
}

func (w *ConfigWizard) promptChoice(question string, choices []string, defaultChoice string) string {
choiceStr := strings.Join(choices, "/")
response := w.promptWithDefault(fmt.Sprintf("%s (%s)", question, choiceStr), defaultChoice)

// Validate choice
for _, choice := range choices {
if strings.EqualFold(response, choice) {
return strings.ToLower(choice)
}
}

// If invalid, return default
return defaultChoice
}

func (w *ConfigWizard) promptInt(question string, defaultValue int) int {
response := w.promptWithDefault(question, fmt.Sprintf("%d", defaultValue))

var result int
_, err := fmt.Sscanf(response, "%d", &result)
if err != nil {
return defaultValue
}
return result
}

func (w *ConfigWizard) promptPassword(question string) string {
// In real implementation, use terminal library for hidden input
// For now, just prompt normally
return w.prompt(question)
}
