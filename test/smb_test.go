package test

import (
"context"
"fmt"
"path/filepath"
"time"

"midarda-backup/internal/config"
"midarda-backup/internal/destination/smb"
)

// TestSMBDelivery тестирует SMB доставку
func TestSMBDelivery() {
fmt.Println("=== Testing SMB Destination Delivery ===")

// Создаем тестовую конфигурацию
smbConfig := config.SMBDestinationConfig{
Enabled:         true,
SharePath:       "\\\\test-server\\backups",
Username:        "backupuser",
Password:        "password123",
Timeout:         5 * time.Minute,
VerifyAfterCopy: true,
TempFilePrefix:  ".partial-",
BufferSize:      64 * 1024,
}

// Создаем SMB клиента
client, err := smb.NewSMBClient(smb.SMBConfig{
Enabled:         smbConfig.Enabled,
SharePath:       smbConfig.SharePath,
Username:        smbConfig.Username,
Password:        smbConfig.Password,
Timeout:         smbConfig.Timeout,
VerifyAfterCopy: smbConfig.VerifyAfterCopy,
TempFilePrefix:  smbConfig.TempFilePrefix,
BufferSize:      smbConfig.BufferSize,
})

if err != nil {
fmt.Printf("Failed to create SMB client: %v\n", err)
return
}

fmt.Printf("Created SMB client for: %s\n", smbConfig.SharePath)

// Создаем контекст с таймаутом
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// Тестовые пути
localTestFile := "test_backup.bak"
remotePath := "daily_backups\\database_backup_20241215.bak"

// Симулируем загрузку
fmt.Println("\nSimulating file upload...")
err = client.Put(ctx, localTestFile, remotePath)
if err != nil {
fmt.Printf("Upload failed: %v\n", err)
} else {
fmt.Println("✓ Upload simulation successful")
}

// Тестируем менеджер
fmt.Println("\n=== Testing SMB Manager ===")
manager := smb.NewSMBManager()

// Добавляем несколько клиентов
configs := map[string]smb.SMBConfig{
"primary": {
Enabled:   true,
SharePath: "\\\\server1\\backups",
},
"secondary": {
Enabled:   true,
SharePath: "\\\\server2\\archive",
},
"disabled": {
Enabled: false,
},
}

for name, cfg := range configs {
if err := manager.AddClient(name, cfg); err != nil {
fmt.Printf("Failed to add client %s: %v\n", name, err)
}
}

// Показываем список клиентов
fmt.Println("\nActive SMB clients:")
for _, name := range manager.ListClients() {
fmt.Printf("  - %s\n", name)
}

// Тестируем получение клиента
if client, exists := manager.GetClient("primary"); exists {
fmt.Printf("\nRetrieved client 'primary': %s\n", client.Name())
}

// Очищаем
manager.Close()
fmt.Println("\n✓ All SMB tests completed")
}

// TestSMBConfigValidation тестирует валидацию конфигурации SMB
func TestSMBConfigValidation() {
fmt.Println("\n=== Testing SMB Configuration Validation ===")

testCases := []struct {
name   string
config config.SMBDestinationConfig
shouldPass bool
}{
{
name: "Valid config",
config: config.SMBDestinationConfig{
Enabled:   true,
SharePath: "\\\\server\\share",
Username:  "user",
Password:  "pass",
},
shouldPass: true,
},
{
name: "Missing share path",
config: config.SMBDestinationConfig{
Enabled: true,
},
shouldPass: false,
},
{
name: "Invalid UNC path",
config: config.SMBDestinationConfig{
Enabled:   true,
SharePath: "invalid_path",
},
shouldPass: false,
},
{
name: "Username without password",
config: config.SMBDestinationConfig{
Enabled:   true,
SharePath: "\\\\server\\share",
Username:  "user",
},
shouldPass: false,
},
{
name: "Disabled config (always valid)",
config: config.SMBDestinationConfig{
Enabled: false,
},
shouldPass: true,
},
}

for _, tc := range testCases {
err := tc.config.Validate()
passed := (err == nil)

if passed == tc.shouldPass {
fmt.Printf("✓ %s: %s\n", tc.name, statusMessage(passed))
} else {
fmt.Printf("✗ %s: expected %s, got %s (error: %v)\n", 
tc.name, statusMessage(tc.shouldPass), statusMessage(passed), err)
}
}
}

// statusMessage возвращает сообщение о статусе
func statusMessage(passed bool) string {
if passed {
return "PASSED"
}
return "FAILED"
}

// TestMain точка входа для тестов
func TestMain() {
fmt.Println("Starting SMB delivery system tests...")
TestSMBConfigValidation()
TestSMBDelivery()
fmt.Println("\n=== All SMB Tests Completed ===")
}
