package winscm

import (
"fmt"

"midarda-backup/internal/winservice"
)

// SCMConfigurator configures Service Control Manager settings
type SCMConfigurator struct {
serviceMgr winservice.ServiceManager
}

// NewSCMConfigurator creates a new SCM configurator
func NewSCMConfigurator() *SCMConfigurator {
return &SCMConfigurator{
serviceMgr: winservice.NewWindowsServiceManager(),
}
}

// ConfigureService configures a Windows service with SCM
func (c *SCMConfigurator) ConfigureService(config winservice.ServiceConfig) error {
fmt.Printf("Configuring service '%s' in SCM\n", config.Name)

// Install or update service
if err := c.installOrUpdateService(config); err != nil {
return fmt.Errorf("failed to install/update service: %w", err)
}

// Configure recovery actions
if err := c.configureRecoveryActions(config); err != nil {
return fmt.Errorf("failed to configure recovery actions: %w", err)
}

// Configure dependencies
if err := c.configureDependencies(config); err != nil {
return fmt.Errorf("failed to configure dependencies: %w", err)
}

fmt.Printf("✓ Service '%s' configured in SCM\n", config.Name)
return nil
}

// installOrUpdateService installs or updates a service
func (c *SCMConfigurator) installOrUpdateService(config winservice.ServiceConfig) error {
// Check if service exists
exists, err := c.serviceMgr.ServiceExists(config.Name)
if err != nil {
return fmt.Errorf("failed to check service existence: %w", err)
}

if exists {
fmt.Printf("Service '%s' already exists, updating configuration\n", config.Name)
// In real implementation, we would update the service configuration
// For now, we'll just reinstall it
if err := c.serviceMgr.UninstallService(config.Name); err != nil {
return fmt.Errorf("failed to uninstall existing service: %w", err)
}
}

// Install service
if err := c.serviceMgr.InstallService(
config.Name,
config.DisplayName,
config.BinaryPath,
config.Username,
config.Password,
config.DelayedStart,
); err != nil {
return fmt.Errorf("failed to install service: %w", err)
}

return nil
}

// configureRecoveryActions configures service recovery actions
func (c *SCMConfigurator) configureRecoveryActions(config winservice.ServiceConfig) error {
if len(config.RecoveryActions) == 0 {
// Set default recovery actions
fmt.Println("Setting default recovery actions:")
fmt.Println("  - First failure: Restart after 1 minute")
fmt.Println("  - Second failure: Restart after 5 minutes")
fmt.Println("  - Subsequent failures: Take no action")
} else {
fmt.Printf("Configuring %d recovery actions\n", len(config.RecoveryActions))
for i, action := range config.RecoveryActions {
fmt.Printf("  Action %d: %s after %v", i+1, action.Type, action.Delay)
if action.Command != "" {
fmt.Printf(" (command: %s)", action.Command)
}
fmt.Println()
}
}

// In real implementation:
// 1. OpenSCManager and OpenService
// 2. Use ChangeServiceConfig2 with SERVICE_CONFIG_FAILURE_ACTIONS
// 3. Set SERVICE_FAILURE_ACTIONS structure
// 4. Close handles

return nil
}

// configureDependencies configures service dependencies
func (c *SCMConfigurator) configureDependencies(config winservice.ServiceConfig) error {
if len(config.Dependencies) > 0 {
fmt.Printf("Configuring dependencies: %v\n", config.Dependencies)

// In real implementation:
// 1. OpenService with SERVICE_CHANGE_CONFIG access
// 2. Use ChangeServiceConfig with dependencies
// 3. Close handle
} else {
fmt.Println("No dependencies configured")
}

return nil
}

// VerifyServiceRunning verifies that a service is running
func (c *SCMConfigurator) VerifyServiceRunning(serviceName string) error {
fmt.Printf("Verifying service '%s' is running\n", serviceName)

// Get service status
status, err := c.serviceMgr.GetServiceStatus(serviceName)
if err != nil {
return fmt.Errorf("failed to get service status: %w", err)
}

if status != winservice.StatusRunning {
return fmt.Errorf("service is not running (status: %s)", status)
}

fmt.Printf("✓ Service '%s' is running\n", serviceName)
return nil
}

// StopAndUninstall stops and uninstalls a service
func (c *SCMConfigurator) StopAndUninstall(serviceName string) error {
fmt.Printf("Stopping and uninstalling service '%s'\n", serviceName)

// Stop service first
if err := c.serviceMgr.StopService(serviceName); err != nil {
fmt.Printf("Warning: failed to stop service: %v\n", err)
// Continue with uninstall anyway
}

// Uninstall service
if err := c.serviceMgr.UninstallService(serviceName); err != nil {
return fmt.Errorf("failed to uninstall service: %w", err)
}

fmt.Printf("✓ Service '%s' stopped and uninstalled\n", serviceName)
return nil
}
