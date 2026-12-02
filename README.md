# Midarda-Backup System

Windows backup service for monitoring directories and delivering files to SMB/FTP destinations.

## Current Implementation Status

### ✅ Completed Tasks

#### Phase 1: Infrastructure & Interfaces
- **1.1** Go module structure and basic packages
- **1.2** Configuration module with TOML parsing and validation
- **1.3** Logging system with rotation (5MB × 5) and Russian language support

#### Phase 2: Installer & Service Lifecycle  
- **2.1** Installer modes with administrative privilege checks
- **2.2** Windows service account management
- **2.3** File operations with EFS encryption and ACL configuration

#### Phase 2.4 (Partially Complete): Windows Service Registration
- Service registration with SCM
- Recovery policy configuration
- Basic service lifecycle management

### 🔄 In Progress
- **2.4** Windows service lifecycle completion
- **2.5** Configuration wizard

### 📋 Next Ready Tasks
- **2.5** Configuration wizard and access verification
- **3.1** Directory monitoring via ReadDirectoryChangesW

## Project Structure

```
Midarda-Backup/
├── cmd/
│   ├── installer/     # Console installer executable
│   └── service/       # Windows service executable
├── internal/
│   ├── app/          # Core interfaces
│   ├── config/       # Configuration parsing and validation
│   ├── installer/    # Installation logic
│   ├── winaccount/   # Windows account management
│   ├── winefs/       # EFS and ACL operations
│   ├── winservice/   # Windows service management
│   ├── winscm/       # SCM configuration
│   └── observability/# Logging system
```

## Building and Testing

```bash
# Build installer
go build ./cmd/installer

# Build service
go build ./cmd/service

# Run tests
go test ./...
```

## Installation Flow

1. **Platform validation** - Windows Server amd64 only
2. **Administrative privileges** - UAC elevation if needed
3. **Service account setup** - Create/update 'midarda-backup' user
4. **Directory preparation** - Create %ProgramData%\Midarda-Backup
5. **File deployment** - Copy application files atomically
6. **EFS encryption** - Encrypt configuration file
7. **ACL configuration** - Set permissions for service account only
8. **Service registration** - Register with Windows SCM
9. **Service startup** - Start and verify service health
10. **Configuration wizard** - Interactive setup

## Configuration

Configuration uses TOML format with strict validation:
- File masks for backup detection
- SMB and/or FTP destination configuration
- MSSQL integrity verification
- Retry policies and timeouts
- Email notifications
- Health API settings

## Logging

- UTF-8 encoded logs with Russian language support
- Log rotation at 5MB, keeping 5 archived files
- Secure masking of passwords and secrets
- DEBUG/INFO/WARN/ERROR levels

## Next Steps

1. Complete Windows service lifecycle implementation
2. Implement configuration wizard
3. Add directory monitoring with ReadDirectoryChangesW
4. Implement file stabilization logic
5. Add MSSQL backup verification
6. Implement SMB and FTP delivery
7. Add retry policies and resilience features
8. Implement health and metrics APIs
9. Add email notifications
10. Create comprehensive tests

## Requirements Coverage

This implementation covers requirements:
- R1, R2 (Installer functionality)
- R3, R4, R5 (Service account, EFS, ACL, SCM)
- R7, R15 (Configuration, Logging)
- Additional requirements will be covered as implementation progresses
