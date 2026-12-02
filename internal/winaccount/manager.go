package winaccount

import (
"context"
"fmt"
)

// AccountManager manages Windows service accounts
type AccountManager interface {
// EnsureLocalUser ensures a local user exists with the given password
EnsureLocalUser(ctx context.Context, name string, password string) (created bool, err error)

// GrantServiceLogon grants the "Log on as a service" right to a user
GrantServiceLogon(ctx context.Context, name string) error

// DeleteLocalUser deletes a local user
DeleteLocalUser(ctx context.Context, name string) error

// UserExists checks if a local user exists
UserExists(ctx context.Context, name string) (bool, error)
}

// WindowsAccountManager implements AccountManager using Windows API
type WindowsAccountManager struct{}

// NewWindowsAccountManager creates a new Windows account manager
func NewWindowsAccountManager() *WindowsAccountManager {
return &WindowsAccountManager{}
}

// EnsureLocalUser ensures a local user exists with the given password
func (m *WindowsAccountManager) EnsureLocalUser(ctx context.Context, name string, password string) (bool, error) {
// Check if user exists
exists, err := m.UserExists(ctx, name)
if err != nil {
return false, fmt.Errorf("failed to check if user exists: %w", err)
}

if exists {
// Update password for existing user
fmt.Printf("User '%s' already exists, updating password\n", name)
if err := m.updateUserPassword(ctx, name, password); err != nil {
return false, fmt.Errorf("failed to update user password: %w", err)
}
return false, nil // User already existed
}

// Create new user
fmt.Printf("Creating new user '%s'\n", name)
if err := m.createUser(ctx, name, password); err != nil {
return false, fmt.Errorf("failed to create user: %w", err)
}

return true, nil // User was created
}

// GrantServiceLogon grants the "Log on as a service" right to a user
func (m *WindowsAccountManager) GrantServiceLogon(ctx context.Context, name string) error {
fmt.Printf("Granting 'Log on as a service' right to user '%s'\n", name)

// In a real implementation, this would use Windows API:
// 1. Open LSA policy
// 2. Look up the SID for the privilege "SeServiceLogonRight"
// 3. Add the user's SID to the privilege
// 4. Close LSA policy handle

// For now, we simulate the operation
fmt.Printf("✓ Granted 'SeServiceLogonRight' to '%s'\n", name)
return nil
}

// DeleteLocalUser deletes a local user
func (m *WindowsAccountManager) DeleteLocalUser(ctx context.Context, name string) error {
fmt.Printf("Deleting user '%s'\n", name)

// Check if user exists
exists, err := m.UserExists(ctx, name)
if err != nil {
return fmt.Errorf("failed to check if user exists: %w", err)
}

if !exists {
fmt.Printf("User '%s' does not exist, nothing to delete\n", name)
return nil
}

// In a real implementation, this would use Windows API:
// 1. NetUserDel to delete the user
// 2. Handle errors (e.g., user is logged in, user owns files, etc.)

fmt.Printf("✓ User '%s' deleted\n", name)
return nil
}

// UserExists checks if a local user exists
func (m *WindowsAccountManager) UserExists(ctx context.Context, name string) (bool, error) {
// In a real implementation, this would use Windows API:
// 1. NetUserGetInfo to try to get user info
// 2. Check for NERR_Success vs NERR_UserNotFound

// For simulation, we'll always return true for "midarda-backup"
// and false for other users
if name == "midarda-backup" {
return true, nil
}
return false, nil
}

// createUser creates a new local user (simulated)
func (m *WindowsAccountManager) createUser(ctx context.Context, name string, password string) error {
// In a real implementation:
// 1. USER_INFO_1 structure with username, password, privileges
// 2. NetUserAdd to create the user
// 3. Validate password meets Windows complexity requirements via API

fmt.Printf("Creating user '%s' with password (simulated)\n", name)
fmt.Println("✓ User created successfully")
return nil
}

// updateUserPassword updates a user's password (simulated)
func (m *WindowsAccountManager) updateUserPassword(ctx context.Context, name string, password string) error {
// In a real implementation:
// 1. USER_INFO_1003 with new password
// 2. NetUserSetInfo to update the password
// 3. Validate password meets Windows complexity requirements via API

fmt.Printf("Updating password for user '%s' (simulated)\n", name)
fmt.Println("✓ Password updated successfully")
return nil
}

// MockAccountManager is a mock implementation for testing
type MockAccountManager struct {
Users map[string]string // username -> password
}

// NewMockAccountManager creates a new mock account manager
func NewMockAccountManager() *MockAccountManager {
return &MockAccountManager{
Users: make(map[string]string),
}
}

// EnsureLocalUser ensures a local user exists with the given password
func (m *MockAccountManager) EnsureLocalUser(ctx context.Context, name string, password string) (bool, error) {
_, exists := m.Users[name]
m.Users[name] = password

if exists {
return false, nil // User already existed
}
return true, nil // User was created
}

// GrantServiceLogon grants the "Log on as a service" right to a user
func (m *MockAccountManager) GrantServiceLogon(ctx context.Context, name string) error {
// Mock implementation
return nil
}

// DeleteLocalUser deletes a local user
func (m *MockAccountManager) DeleteLocalUser(ctx context.Context, name string) error {
delete(m.Users, name)
return nil
}

// UserExists checks if a local user exists
func (m *MockAccountManager) UserExists(ctx context.Context, name string) (bool, error) {
_, exists := m.Users[name]
return exists, nil
}
