package installer

import (
"context"
"fmt"
"os"
"path/filepath"

"midarda-backup/internal/winefs"
)

// FileOperations handles all file-related operations during installation
type FileOperations struct {
efsManager  winefs.EFSManager
aclManager  winefs.ACLManager
fileManager winefs.FileManager
}

// NewFileOperations creates a new FileOperations instance
func NewFileOperations() *FileOperations {
return &FileOperations{
efsManager:  winefs.NewWindowsEFSManager(),
aclManager:  winefs.NewWindowsACLManager(),
fileManager: winefs.NewWindowsFileManager(),
}
}

// DeployFiles deploys application files to ProgramData
func (f *FileOperations) DeployFiles(sourceDir, targetDir string) error {
fmt.Printf("Deploying files from '%s' to '%s'\n", sourceDir, targetDir)

// In real implementation:
// 1. Enumerate files in source directory
// 2. Copy each file atomically
// 3. Handle subdirectories recursively

// Example files to deploy
files := []string{
"midarda-backup-service.exe",
"config.toml.example",
"README.md",
}

for _, file := range files {
src := filepath.Join(sourceDir, file)
dst := filepath.Join(targetDir, file)

if err := f.fileManager.AtomicCopy(src, dst); err != nil {
return fmt.Errorf("failed to copy %s: %w", file, err)
}
}

fmt.Printf("✓ Files deployed successfully\n")
return nil
}

// SetupEFSEncryption sets up EFS encryption for configuration file
func (f *FileOperations) SetupEFSEncryption(ctx context.Context, configPath, username string) error {
fmt.Printf("Setting up EFS encryption for '%s' under user '%s'\n", configPath, username)

// Step 1: Check if file exists
if _, err := os.Stat(configPath); err != nil {
return fmt.Errorf("config file does not exist: %w", err)
}

// Step 2: Encrypt with EFS
if err := f.efsManager.EncryptFile(ctx, configPath, username); err != nil {
return fmt.Errorf("failed to encrypt file with EFS: %w", err)
}

// Step 3: Verify encryption
encrypted, err := f.efsManager.IsEncrypted(configPath)
if err != nil {
return fmt.Errorf("failed to verify encryption: %w", err)
}

if !encrypted {
return fmt.Errorf("file was not encrypted after EFS operation")
}

fmt.Printf("✓ EFS encryption setup completed\n")
return nil
}

// SetupACLs sets up ACLs for the application directory
func (f *FileOperations) SetupACLs(appDir, username string) error {
fmt.Printf("Setting up ACLs for directory '%s'\n", appDir)

// Step 1: Set owner to service account
if err := f.aclManager.SetOwner(appDir, username); err != nil {
return fmt.Errorf("failed to set owner: %w", err)
}

// Step 2: Disable inheritance
if err := f.aclManager.DisableInheritance(appDir); err != nil {
return fmt.Errorf("failed to disable inheritance: %w", err)
}

// Step 3: Remove all ACEs except midarda-backup and SYSTEM
keepUsers := []string{username, "SYSTEM"}
if err := f.aclManager.RemoveAllACEs(appDir, keepUsers); err != nil {
return fmt.Errorf("failed to remove ACEs: %w", err)
}

// Step 4: Set permissions for midarda-backup user
permissions := []string{"FULL_CONTROL"}
if err := f.aclManager.SetACL(appDir, username, permissions); err != nil {
return fmt.Errorf("failed to set ACL for %s: %w", username, err)
}

// Step 5: Set permissions for SYSTEM
if err := f.aclManager.SetACL(appDir, "SYSTEM", permissions); err != nil {
return fmt.Errorf("failed to set ACL for SYSTEM: %w", err)
}

fmt.Printf("✓ ACLs setup completed\n")
return nil
}

// VerifyAccess verifies that the service account can access encrypted config
func (f *FileOperations) VerifyAccess(configPath string) error {
fmt.Printf("Verifying access to encrypted config: '%s'\n", configPath)

// Check if file is encrypted
encrypted, err := f.efsManager.IsEncrypted(configPath)
if err != nil {
return fmt.Errorf("failed to check encryption: %w", err)
}

if !encrypted {
return fmt.Errorf("config file is not encrypted")
}

// Check if service account can decrypt
canDecrypt, err := f.efsManager.CanDecrypt(configPath)
if err != nil {
return fmt.Errorf("failed to check decrypt capability: %w", err)
}

if !canDecrypt {
return fmt.Errorf("service account cannot decrypt the config file")
}

fmt.Printf("✓ Access verification passed\n")
return nil
}
