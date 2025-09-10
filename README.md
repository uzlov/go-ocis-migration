# OCIS Migration Tool - Alfresco to OCIS

## Overview

This migration tool facilitates the migration of data from Alfresco export to ownCloud Infinite Scale (OCIS) platform. It processes both user directories from Alfresco exports (`Company Home/User Homes`) and site directories (`Company Home/Sites`) and creates corresponding user drives and site drives in OCIS with proper permissions, directory structures, and file content migration.

**Location**: `/home/.../go-ocis-migration`

## Features

- **User Resolution**: Automatically maps Alfresco users to OCIS users
- **Drive Management**: Creates user drives with configurable naming patterns
- **Permission Management**: Applies group-based permissions according to configuration
- **Directory Structure**: Creates configured directory trees based on user groups
- **File Migration**: Recursively migrates files and directories
- **Error Handling**: Comprehensive error handling with detailed reporting
- **Dry Run Mode**: Test migrations without making actual changes
- **Batch Processing**: Process users in configurable batches
- **Progress Tracking**: Detailed migration progress and summary reporting
- **Site Migration**: Migrates Alfresco sites with GitLab integration
- **Dynamic Site Classification**: Automatically detects site type from GitLab project topics
- **Site Member Management**: Invites individual site members based on GitLab project members
- **Site Directory Structure**: Creates site-type-specific directory trees

## Architecture

The migration tool is built on top of the existing OCIS API testing framework and leverages:

- **Provider Pattern**: Central orchestrator for all API interactions
- **Service Layer Architecture**: Utilizes existing user, drive, file, and permission services
- **Multi-API Integration**: Coordinates Graph API, WebDAV, and custom OCIS APIs
- **Configuration-Driven**: YAML-based configuration with command-line overrides
- **GitLab Integration**: Site migration with dynamic classification and member management

## File Structure

```
main.go                 # CLI interface and orchestration (130 lines)
migration.go            # Core migration logic (565 lines)
user_service.go         # User resolution service (103 lines)
drive_service.go        # Drive/space management (248 lines)
file_service.go         # File operations service (121 lines)
permission_service.go   # Permission management (314 lines)
site_migration.go       # Site migration logic (300+ lines)
gitlab_client.go        # GitLab API integration (200+ lines)
gitlab_service.go       # GitLab service layer (80+ lines)
utils.go                # Shared utilities and types (93 lines)
config.yaml             # Configuration with migration settings
config.site.yaml        # Site migration configuration with GitLab settings
services/errors.go      # Structured error handling (61 lines)
docs/docs.go           # OCIS client configuration (16 lines)
export/                # Alfresco export data directory
.roo/memory-bank/      # Project documentation system
README.md              # This documentation
```

## Configuration

### Migration Settings in config.yaml

```yaml
migration:
  source_path: "export/Company Home/User Homes"
  skip_extensions: 
    - ".metadata.properties.xml"
  batch_size: 10
  dry_run: false
  max_file_size: "100MB"
  supported_formats: ["pdf", "doc", "docx", "jpg", "png", "txt"]
  continue_on_error: true
  max_retries: 3
  retry_delay: 5
  skip_directories:
    - "surf-config"
  flatten_tree_directories:
    - "documentLibrary"
```

### Directory Handling Options

**skip_directories**: List of directory names that should be completely skipped during migration. These directories and their contents will not be processed or migrated.

**flatten_tree_directories**: List of directory names that should be flattened during migration. The directory itself will not be created, but its contents (files and subdirectories) will be promoted to the parent level.

Example flatten behavior:
```
Source: Test-flatten/subfolder1/file1.txt
Target: subfolder1/file1.txt (Test-flatten level is skipped)
```

### Site Migration Configuration

For site migration, you can use the site-specific configuration file (`config.site.yaml`):

```yaml
# Site Migration Settings
migration:
  entity: "site"
  source_path: "export/Company Home/Sites"
  skip_extensions:
    - ".metadata.properties.xml"
  batch_size: 10
  dry_run: false
  continue_on_error: true
  skip_directories:
    - "surf-config"
  flatten_tree_directories:
    - "documentLibrary"

# GitLab Integration for Site Migration
gitlab:
  host: "https://projects.lemissa.tech"
  basic_auth_base64: "cW1hcmllOlFNMTNzazM3IQ=="
  private_token: "glpat-upz1BFLYzoB2lIo3G-_d3W86MQp1OjNnCA.01.0y034e8e2"
  include_members: true

# Site Directory Structures
share:
  defaultInitiativeDirectoriesTree:
    internal-project:
      - "1 Legal"
      - "2 Finance"
      - "3 Management"
      - "4 Production"
      - "5 Partnership"
    pre-sales:
      - "1 Legal"
      - "2 Requirements"
      - "3 Sales proposal"
    program:
      - "1 Legal"
      - "2 Finance"
      - "3 Management"
      - "4 Production"
      - "5 Partnership"
```

### OCIS Connection Configuration

```yaml
# Optional OCIS connection overrides
ocis:
  host: "ocis.owncloud.test"
  username: "admin"
  password: "your-password"
```

## Usage

### Prerequisites

1. **OCIS Instance**: Running OCIS instance with admin access
2. **Export Data**: Alfresco export in the expected directory structure
3. **Go Environment**: Go 1.23.0+ with required dependencies
4. **Configuration**: Properly configured `config.yaml` file

### Running the Migration

#### Method 1: Build Executable (Recommended)

```bash
-config string
    Path to configuration file (default "config.yaml")
-dry-run
    Run in dry-run mode (no actual changes) (default false)
-batch-size int
    Number of users to process in each batch (default 10)
-source string
    Source path for migration (default "export/Company Home/User Homes")
-help
    Show help message
# Build migration executable
CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -tags migration -o migration .

# Run migration
./migration [options]
```

#### Method 2: Direct Execution

```bash
# Run directly with Go
CGO_ENABLED=0 GOOS=linux go run . [options]
```

### Command Line Options

```bash
-config string
    Path to configuration file (default "config.yaml")
-dry-run
    Run in dry-run mode (no actual changes) (default false)
-batch-size int
    Number of users to process in each batch (default 10)
-source string
    Source path for migration (default "export/Company Home/User Homes")
-help
    Show help message
```

### Examples

```bash
# Show help and usage information
./migration -help

# Dry run migration to test (no actual changes)
./migration -dry-run

# Real migration with custom batch size
./migration -batch-size 5

# Migration with custom source path
./migration -source '/path/to/export/Company Home/User Homes'

# Migration with custom config file
./migration -config /path/to/custom-config.yaml

# Combined options - dry run with custom batch size and source
./migration -dry-run -batch-size 3 -source './export/Company Home/User Homes'
```

## Migration Process

### Step-by-Step Process

#### User Migration Process
1. **Source Validation**: Verifies source directory exists and is accessible
2. **User Discovery**: Scans for user directories in the source path
3. **Batch Processing**: Processes users in configurable batches
4. **User Resolution**: Maps each user directory to an OCIS user
5. **Drive Creation**: Creates or retrieves user drives with proper naming
6. **Permission Setup**: Cleans and applies drive-level permissions
7. **Directory Creation**: Creates configured directory structures
8. **File Migration**: Recursively migrates files and directories
9. **Directory Permissions**: Applies directory-specific permissions
10. **Reporting**: Generates detailed migration summary

#### Site Migration Process
1. **Source Validation**: Verifies site source directory exists and is accessible
2. **Site Discovery**: Scans for site directories in the source path
3. **Batch Processing**: Processes sites in configurable batches
4. **Site Resolution**: Maps each site directory to GitLab project for dynamic classification
5. **Drive Creation**: Creates or retrieves site drives with GitLab-derived naming (`sitename::kind`)
6. **Permission Setup**: Cleans and applies drive-level permissions for groups and members
7. **Directory Creation**: Creates configured site-type-specific directory structures
8. **File Migration**: Recursively migrates files and directories
9. **Member Invitation**: Invites individual GitLab project members to site drives
10. **Directory Permissions**: Applies directory-specific permissions
11. **Reporting**: Generates detailed migration summary

### User Resolution Logic

The migration tool uses a two-step process to map Alfresco usernames to OCIS users:

```
Username Directory → Search by exact username match
                  ↓
                  → Check OnPremisesSamAccountName field
                  ↓ If found
                  → Map to OCIS user and proceed with migration
                  ↓ If not found
                  → Skip user with error log
```

**Important**: Users must exist in OCIS before migration. The tool does not create new users.

### Permission Application

```
User Groups → Extract from user.MemberOf in OCIS
           ↓
           → Match against defaultPersonDirectoriesTree config keys
           ↓
           → Create drive with naming pattern (e.g., "person - username::groupname")
           ↓
           → Create directories from group configuration
           ↓
           → Apply drive-level permissions for user and groups
           ↓
           → Apply directory-specific permissions per configuration
```

#### Site Permission Application
```
Site Type → Determine from GitLab project topics (kind.*)
        ↓
        → Match against defaultInitiativeDirectoriesTree config keys
        ↓
        → Create drive with naming pattern (e.g., "sitename::kind")
        ↓
        → Create directories from site-type configuration
        ↓
        → Apply drive-level permissions for groups
        ↓
        → Apply directory-specific permissions per configuration
        ↓
        → Invite individual GitLab project members to drive
```

## Expected Directory Structure

### Source (Alfresco Export)

```
export/Company Home/User Homes/
├── username1/
│   ├── *.metadata.properties.xml (ignored)
│   ├── Contract/
│   │   ├── document1.pdf
│   │   └── document2.doc
│   ├── Legal/
│   └── Pay slips/
├── username2/
└── username3/
```

### Target (OCIS)

```
OCIS User Drives:
├── "person - username1" (drive) or "person - username1::sig.vendor" (with group)
│   ├── Contract/ (with group permissions from config)
│   ├── Legal/ (with group permissions from config)
│   ├── Pay slips/ (with group permissions from config)
│   └── [migrated files and directories maintaining original structure]
└── "person - username2" (drive)
```

**Drive Naming**: The tool uses the configured `spaceNameFormat` from config.yaml (default: "person - %s") and appends group information if user belongs to a group in `defaultPersonDirectoriesTree`.

### Site Migration Directory Structure

For site migration, the tool expects the following directory structure:

```
export/Company Home/Sites/
├── sitename1/
│   ├── *.metadata.properties.xml (ignored)
│   ├── documentLibrary/
│   │   ├── 1 Legal/
│   │   │   ├── document1.pdf
│   │   │   └── document2.doc
│   │   ├── 2 Finance/
│   │   └── 3 Management/
│   └── surf-config/ (skipped by default)
├── sitename2/
└── sitename3/
```

The target structure in OCIS will be:

```
OCIS Site Drives:
├── "sitename1::internal-project" (drive with GitLab-derived type)
│   ├── 1 Legal/ (with configured permissions)
│   ├── 2 Finance/ (with configured permissions)
│   ├── 3 Management/ (with configured permissions)
│   └── [migrated files and directories maintaining original structure]
└── "sitename2::pre-sales" (drive with GitLab-derived type)
```

**Site Drive Naming**: The tool uses the format `sitename::kind` where `kind` is dynamically determined from GitLab project topics (e.g., "kind.internal-project" → "internal-project"). If GitLab integration fails or is disabled, it falls back to a default type.

## Error Handling

### Error Categories

1. **User-level Errors**: User not found, drive creation failures
2. **File-level Errors**: File upload failures, permission errors
3. **Permission Errors**: Group assignment failures, role mapping issues
4. **System Errors**: Network issues, API failures

### Error Recovery

- **Continue on Error**: Configurable option to continue processing after errors
- **Retry Logic**: Automatic retries with exponential backoff
- **Detailed Logging**: Comprehensive error reporting with context
- **Partial Success**: Users can be partially migrated with warnings

## Migration Report

### Success Metrics

```
🎯 MIGRATION SUMMARY
====================
⏱️  Duration: 5m 32s
👥 Total Users: 25
✅ Processed Users: 23  
⏭️  Skipped Users: 2
📄 Total Files: 1,247
✅ Migrated Files: 1,198
❌ Failed Files: 49
⚠️  Total Errors: 15
📊 Success Rate: 92.0%
```

### Error Details

- User resolution failures with attempted lookup methods
- File upload failures with file paths and error details
- Permission application failures with context
- System-level errors with timestamps

## Troubleshooting

### Common Issues

1. **User Not Found**
   - Verify user exists in OCIS
   - Check email domain configuration
   - Verify OnPremisesSamAccountName mapping

2. **Permission Failures**
   - Verify group configurations in config.yaml
   - Check role UUID mappings
   - Ensure user has proper group memberships

3. **File Upload Failures**
   - Check file size limits
   - Verify WebDAV connectivity
   - Check file format restrictions

4. **Drive Creation Issues**
   - Verify space naming format
   - Check drive type permissions
   - Ensure adequate OCIS storage

### Debugging

1. **Enable Dry Run**: Test without making changes
2. **Reduce Batch Size**: Process fewer users at once
3. **Check Logs**: Review detailed error messages
4. **Verify Config**: Validate configuration settings
5. **Test Connectivity**: Ensure OCIS API accessibility

## Performance Considerations

- **Batch Size**: Default 10 users per batch, configurable via `-batch-size` or config.yaml
- **File Size**: Large files may require timeout adjustments (configurable in future versions)
- **Network**: File transfers use WebDAV protocol with potential network latency impact
- **Sequential Processing**: Users processed sequentially within each batch
- **Memory Usage**: Files loaded into memory during transfer (suitable for typical document sizes)

## Security Considerations

- **Credentials**: Store OCIS credentials securely
- **File Content**: Files are transferred without content inspection
- **Permissions**: Verify permission configurations match security requirements
- **Audit**: Migration actions are logged for audit purposes

## Extending the Migration Tool

### Adding New Features

1. **Custom File Filters**: Extend `shouldSkipFile()` function in migration.go
2. **Additional Migration Sources**: Modify `getSourceDirectories()` and directory scanning
3. **Custom Permission Logic**: Modify permission service methods
4. **Progress Callbacks**: Extend `MigrationResult` structure and reporting

### Integration Points

- **Service Layer**: Well-defined service boundaries for extension
- **Configuration**: Add new settings to config.yaml migration section
- **Error Handling**: Use structured error types from services/errors.go
- **Reporting**: Extend `MigrationResult` and `printMigrationSummary()`

### Key Extension Areas

```go
// In migration.go - extend migration configuration
type MigrationConfig struct {
    // Add new configuration fields here
}

// In services/errors.go - add new error types
func NewMigrationError(operation, message string, cause error) *ApiError

// In migration.go - extend reporting
type MigrationResult struct {
    // Add new metrics here
}
```

## Support and Maintenance

For issues, questions, or contributions:

1. Review this documentation
2. Check existing OCIS API test patterns
3. Examine migration logs and error messages
4. Test with dry-run mode first
5. Verify configuration settings

The migration tool is designed to be robust, configurable, and maintainable while leveraging the existing OCIS API testing framework's proven patterns and architecture.