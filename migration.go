package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/knadh/koanf/v2"
	libregraph "github.com/owncloud/libre-graph-api-go"
)

// MigrationConfig holds migration-specific configuration
type MigrationConfig struct {
	Entity                 string   `koanf:"entity"`
	SourcePath             string   `koanf:"source_path"`
	SkipExtensions         []string `koanf:"skip_extensions"`
	SkipDirectories        []string `koanf:"skip_directories"`
	FlattenTreeDirectories []string `koanf:"flatten_tree_directories"`
	BatchSize              int      `koanf:"batch_size"`
	DryRun                 bool     `koanf:"dry_run"`
	MaxFileSize            string   `koanf:"max_file_size"`
	SupportedFormats       []string `koanf:"supported_formats"`
	ContinueOnError        bool     `koanf:"continue_on_error"`
	MaxRetries             int      `koanf:"max_retries"`
	RetryDelay             int      `koanf:"retry_delay"`
}

// MigrationResult holds the results of a migration operation
type MigrationResult struct {
	TotalSources     int
	ProcessedSources int
	SkippedSources   int
	TotalFiles       int
	MigratedFiles    int
	FailedFiles      int
	Errors           []string
	StartTime        time.Time
	EndTime          time.Time
}

// SourceMigrationInfo holds information about a source's migration
type SourceMigrationInfo struct {
	Username    string
	Sitename    string
	SpaceName   string
	SiteMembers Users
	SourcePath  string
	User        *libregraph.User
	Drive       *libregraph.Drive
	Space       *Space
	Files       []string
	Directories []string
	Errors      []string
}

// Migrator handles the migration process
type Migrator struct {
	provider *provider
	config   MigrationConfig
	result   *MigrationResult
	groups   *libregraph.CollectionOfGroup
}

// NewMigrator creates a new migrator instance
func NewMigrator(p *provider) *Migrator {
	migrationConfig := MigrationConfig{
		Entity:                 "user",
		SourcePath:             "export/Company Home/User Homes",
		SkipExtensions:         []string{".metadata.properties.xml"},
		SkipDirectories:        []string{},
		FlattenTreeDirectories: []string{},
		BatchSize:              10,
		DryRun:                 false,
		ContinueOnError:        true,
		MaxRetries:             3,
		RetryDelay:             5,
	}

	// Load migration config from main config if available
	if p.config.Exists("migration") {
		p.config.Unmarshal("migration", &migrationConfig)
	}

	// Fetch groups once during initialization
	var groups *libregraph.CollectionOfGroup
	if g, _, err := p.graphApi.GroupsApi.ListGroups(p.graphApiCtx).Execute(); err == nil {
		groups = g
	}

	return &Migrator{
		provider: p,
		config:   migrationConfig,
		result: &MigrationResult{
			StartTime: time.Now(),
			Errors:    []string{},
		},
		groups: groups,
	}
}

// setupDrivePermissions cleans and sets up drive permissions
func (m *Migrator) setupDrivePermissions(sourceInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would setup permissions for drive\n")
		return nil
	}

	// Use groups fetched during initialization
	if m.groups == nil {
		return fmt.Errorf("groups not available")
	}

	spacePermissionsPerGroups := m.provider.config.StringMap("share.spacePermissionsPerGroups")

	switch m.config.Entity {
	case "user":
		// Clean existing permissions
		m.provider.cleanPermissionsOfDrive(sourceInfo.Drive, sourceInfo.User, spacePermissionsPerGroups)
		// Invite user to drive
		spacePermission := m.provider.config.String("share.spacePermission")
		m.provider.inviteUserToDrive(sourceInfo.Drive, sourceInfo.User, spacePermission)
	case "site":
		// Clean existing permissions
		m.provider.cleanPermissionsOfDrive(sourceInfo.Drive, &libregraph.User{}, spacePermissionsPerGroups)
		// Invite site members to drive
		if err := m.inviteSiteMembers(sourceInfo); err != nil {
			// Don't fail migration for member invitation errors, just log
			sourceInfo.Errors = append(sourceInfo.Errors, fmt.Sprintf("Site member invitations failed: %v", err))
		}
	}

	// Invite groups to drive
	m.provider.inviteGroupsToDrive(sourceInfo.Drive, m.groups, spacePermissionsPerGroups)

	fmt.Printf("   ✅ Setup drive permissions\n")
	return nil
}

// createConfiguredDirectories creates directories from configuration,
// which are based on user groups or site types.
func (m *Migrator) createConfiguredDirectories(sourceInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would create configured directories\n")
		return nil
	}

	// Get space type from space name
	spaceType := m.provider.getSpaceType(sourceInfo.Space)
	if spaceType == "" {
		fmt.Printf("   ⚠️  No space type found, skipping configured directories\n")
		return nil
	}

	switch m.config.Entity {
	case "user":
		// Load directories for this space type
		var personDirectories []Directory
		configKey := fmt.Sprintf("share.defaultPersonDirectoriesTree.%s", spaceType)
		if err := m.provider.config.UnmarshalWithConf(configKey, &personDirectories, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
			return fmt.Errorf("failed to load directories config for %s: %v", spaceType, err)
		}

		// Create directories
		spacePath := m.provider.getSpacePath(sourceInfo.Space)
		for _, dir := range personDirectories {
			dirPath := fmt.Sprintf("%s/%s", spacePath, dir.Name)
			if err := m.provider.webdavApi.Mkdir(dirPath, 0644); err != nil {
				// Directory might already exist, log but continue
				fmt.Printf("   ⚠️  Failed to create directory %s: %v\n", dir.Name, err)
			} else {
				fmt.Printf("   ✅ Created directory: %s\n", dir.Name)
				sourceInfo.Directories = append(sourceInfo.Directories, dir.Name)
			}
		}
	case "site":
		// Load directories for this space type
		configKey := fmt.Sprintf("share.defaultInitiativeDirectoriesTree.%s", spaceType)
		siteDirectories := m.provider.config.Strings(configKey)

		// Create directories
		spacePath := m.provider.getSpacePath(sourceInfo.Space)
		for _, dir := range siteDirectories {
			dirPath := fmt.Sprintf("%s/%s", spacePath, dir)
			if err := m.provider.webdavApi.Mkdir(dirPath, 0644); err != nil {
				// Directory might already exist, log but continue
				fmt.Printf("   ⚠️  Failed to create directory %s: %v\n", dir, err)
			} else {
				fmt.Printf("   ✅ Created directory: %s\n", dir)
				sourceInfo.Directories = append(sourceInfo.Directories, dir)
			}
		}
	}

	return nil
}

// MigrateSourceDirs starts the migration process
func (m *Migrator) MigrateSourceDirs() (*MigrationResult, error) {
	fmt.Printf("🚀 Starting migration from: %s\n", m.config.SourcePath)
	fmt.Printf("📋 Configuration: DryRun=%v, BatchSize=%d\n", m.config.DryRun, m.config.BatchSize)

	if m.config.DryRun {
		fmt.Println("🔍 DRY RUN MODE - No actual changes will be made")
	}

	// Check if source path exists
	if _, err := os.Stat(m.config.SourcePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("source path does not exist: %s", m.config.SourcePath)
	}

	// Get all source directories
	sourceDirs, err := m.getSourceDirectories()
	if err != nil {
		return nil, fmt.Errorf("failed to get source directories: %v", err)
	}

	m.result.TotalSources = len(sourceDirs)
	fmt.Printf("👥 Found %d source directories\n", m.result.TotalSources)

	// Process source dirs in batches
	for i := 0; i < len(sourceDirs); i += m.config.BatchSize {
		end := i + m.config.BatchSize
		if end > len(sourceDirs) {
			end = len(sourceDirs)
		}

		fmt.Printf("\n📦 Processing batch %d-%d of %d source directories...\n", i+1, end, m.result.TotalSources)

		for j := i; j < end; j++ {
			sourceDir := sourceDirs[j]
			err := error(nil)
			switch m.config.Entity {
			case "user":
				err = m.migrateUser(sourceDir)
			case "site":
				err = m.migrateSite(sourceDir)
			}
			if err != nil {
				m.result.Errors = append(m.result.Errors, fmt.Sprintf("Directory %s: %v", sourceDir, err))
				if !m.config.ContinueOnError {
					return m.result, fmt.Errorf("migration stopped due to error: %v", err)
				}
			}
		}
	}

	m.result.EndTime = time.Now()
	m.printMigrationSummary()

	return m.result, nil
}

// getSourceDirectories gets all directories from the source path
func (m *Migrator) getSourceDirectories() ([]string, error) {
	var sourceDirs []string

	entries, err := os.ReadDir(m.config.SourcePath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			sourceDirs = append(sourceDirs, entry.Name())
		}
	}

	return sourceDirs, nil
}

// migrateSourceFiles migrates all files and directories from source directory
func (m *Migrator) migrateSourceFiles(sourceInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would migrate files from: %s\n", sourceInfo.SourcePath)
		return nil
	}

	return m.migrateDirectory(sourceInfo.SourcePath, sourceInfo.Space, "")
}

// migrateDirectory recursively migrates a directory
func (m *Migrator) migrateDirectory(sourcePath string, space *Space, relativePath string) error {
	entries, err := os.ReadDir(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %v", sourcePath, err)
	}

	for _, entry := range entries {
		entryPath := filepath.Join(sourcePath, entry.Name())
		targetPath := entry.Name()
		if relativePath != "" {
			targetPath = filepath.Join(relativePath, entry.Name())
		}

		if entry.IsDir() {
			// Check if directory should be skipped
			if m.shouldSkipDirectory(entry.Name()) {
				fmt.Printf("   🚫 Skipping directory: %s\n", entry.Name())
				continue
			}

			// Check if directory should be flattened
			if m.shouldFlattenDirectory(entry.Name()) {
				// Process contents without creating the directory
				// Recursively flatten this directory as well
				if err := m.handleFlattenedDirectory(entryPath, space, relativePath); err != nil {
					fmt.Printf("   ⚠️  Failed to flatten directory %s: %v\n", targetPath, err)
				}
			} else {
				// Create directory in OCIS at the current level (flattened)
				spacePath := m.provider.getSpacePath(space)
				dirPath := fmt.Sprintf("%s/%s", spacePath, targetPath)

				if err := m.provider.webdavApi.Mkdir(dirPath, 0644); err != nil {
					fmt.Printf("   ⚠️  Failed to create directory %s: %v\n", targetPath, err)
				} else {
					fmt.Printf("   📁 Created directory: %s\n", targetPath)
				}

				// Recursively migrate subdirectory
				if err := m.migrateDirectory(entryPath, space, targetPath); err != nil {
					fmt.Printf("   ⚠️  Failed to migrate subdirectory %s: %v\n", targetPath, err)
				}
			}
		} else {
			// Skip files by suffix
			// Check if file format is supported before migrating
			if !m.shouldSkipFile(entry.Name()) && m.isSupportedFormat(entry.Name()) {
				// Upload file at the current level
				if err := m.migrateFile(entryPath, space, targetPath); err != nil {
					fmt.Printf("   ⚠️  Failed to migrate file %s: %v\n", targetPath, err)
					m.result.FailedFiles++
				} else {
					fmt.Printf("   📄 Migrated file: %s\n", targetPath)
					m.result.MigratedFiles++
				}
			} else {
				fmt.Printf("   🚫 Skipping unsupported file: %s\n", entry.Name())
			}
			m.result.TotalFiles++
		}
	}

	return nil
}

// migrateFile uploads a single file
func (m *Migrator) migrateFile(sourceFile string, space *Space, targetPath string) error {
	// Read file content
	content, err := os.ReadFile(sourceFile)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %v", sourceFile, err)
	}

	// Create File object
	file := &File{
		Name:    filepath.Base(targetPath),
		Content: content,
		Type:    F,
		URL:     NewURL(space, targetPath),
		Space:   space,
	}

	// Upload file using existing method
	return m.provider.addFile(file, false)
}

// shouldSkipFile checks if a file should be skipped during migration
func (m *Migrator) shouldSkipFile(filename string) bool {
	for _, ext := range m.config.SkipExtensions {
		if strings.HasSuffix(filename, ext) {
			return true
		}
	}
	return false
}

// isSupportedFormat checks if a file extension is in the supported formats list
// Returns true if the file is allowed, false otherwise
// If SupportedFormats is empty, all files are allowed
func (m *Migrator) isSupportedFormat(filename string) bool {
	// If no supported formats are specified, allow all files
	if len(m.config.SupportedFormats) == 0 {
		return true
	}

	// Get file extension
	ext := strings.ToLower(filepath.Ext(filename))
	// Remove the dot from extension
	if len(ext) > 0 {
		ext = ext[1:]
	}

	// Check if extension is in supported formats
	for _, format := range m.config.SupportedFormats {
		if strings.ToLower(format) == ext {
			return true
		}
	}

	return false
}

// shouldFlattenDirectory checks if a directory should be flattened during migration
func (m *Migrator) shouldFlattenDirectory(dirname string) bool {
	for _, dir := range m.config.FlattenTreeDirectories {
		if dirname == dir {
			return true
		}
	}
	return false
}

// handleFlattenedDirectory processes a directory's contents without creating the directory itself
func (m *Migrator) handleFlattenedDirectory(sourcePath string, space *Space, relativePath string) error {
	fmt.Printf("   📂 Flattening directory: %s\n", filepath.Base(sourcePath))

	return m.migrateDirectory(sourcePath, space, relativePath)
}

// shouldSkipDirectory checks if a directory should be skipped during migration
func (m *Migrator) shouldSkipDirectory(dirname string) bool {
	for _, dir := range m.config.SkipDirectories {
		if dirname == dir {
			return true
		}
	}
	return false
}

// printMigrationSummary prints a summary of the migration results
func (m *Migrator) printMigrationSummary() {
	duration := m.result.EndTime.Sub(m.result.StartTime)

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🎯 MIGRATION SUMMARY")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("⏱️  Duration: %v\n", duration.Round(time.Second))
	fmt.Printf("👥 Total Sources: %d\n", m.result.TotalSources)
	fmt.Printf("✅ Processed Sources: %d\n", m.result.ProcessedSources)
	fmt.Printf("⏭️  Skipped Sources: %d\n", m.result.SkippedSources)
	fmt.Printf("📄 Total Files: %d\n", m.result.TotalFiles)
	fmt.Printf("✅ Migrated Files: %d\n", m.result.MigratedFiles)
	fmt.Printf("❌ Failed Files: %d\n", m.result.FailedFiles)
	fmt.Printf("⚠️  Total Errors: %d\n", len(m.result.Errors))

	if len(m.result.Errors) > 0 {
		fmt.Println("\n🔍 ERRORS:")
		for i, err := range m.result.Errors {
			fmt.Printf("%d. %s\n", i+1, err)
		}
	}

	successRate := float64(m.result.ProcessedSources) / float64(m.result.TotalSources) * 100
	fmt.Printf("\n📊 Success Rate: %.1f%%\n", successRate)
	fmt.Println(strings.Repeat("=", 60))
}

// RunMigration is the main entry point for migration
func RunMigration(p *provider) {
	fmt.Println("🚀 Starting OCIS Migration Tool")
	fmt.Println("================================")

	migrator := NewMigrator(p)

	result, err := migrator.MigrateSourceDirs()
	if err != nil {
		fmt.Printf("❌ Migration failed: %v\n", err)
		spew.Dump("Migration result:", result)
		return
	}

	fmt.Println("✅ Migration completed successfully!")

	// Additional result details for debugging if needed
	if len(result.Errors) > 0 {
		spew.Dump("Migration completed with errors:", result)
	}
}
