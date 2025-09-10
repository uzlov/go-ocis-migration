package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"

	"main/docs"
)

// Main function for the migration tool
func main() {
	fmt.Println("🚀 OCIS Migration Tool - Alfresco to OCIS")
	fmt.Println("==========================================")

	// Command line flags for migration
	var (
		configPath = flag.String("config", "config.yaml", "Path to configuration file")
		dryRun     = flag.Bool("dry-run", false, "Run in dry-run mode (no actual changes)")
		batchSize  = flag.Int("batch-size", 0, "Number of users to process in each batch")
		sourcePath = flag.String("source", "", "Source path for migration")
		help       = flag.Bool("help", false, "Show help message")
	)

	flag.Parse()

	if *help {
		showHelp()
		return
	}

	// Load configuration
	config := koanf.New(".")
	if err := config.Load(file.Provider(*configPath), yaml.Parser()); err != nil {
		fmt.Printf("❌ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Override config with command line arguments
	if *dryRun {
		config.Set("migration.dry_run", *dryRun)
	}
	if *batchSize > 0 {
		config.Set("migration.batch_size", *batchSize)
	}
	if *sourcePath != "" {
		config.Set("migration.source_path", *sourcePath)
	}

	// Check if OCIS connection config exists in yaml
	if !config.Exists("ocis") {
		fmt.Println("❌ OCIS connection configuration is missing in config.yaml")
		fmt.Println("   Please add an 'ocis' section with 'host', 'username', and 'password' fields")
		os.Exit(1)
	}

	// Check required OCIS config fields
	if !config.Exists("ocis.host") || !config.Exists("ocis.username") || !config.Exists("ocis.password") {
		fmt.Println("❌ OCIS connection configuration is incomplete in config.yaml")
		fmt.Println("   Required fields: 'ocis.host', 'ocis.username', and 'ocis.password'")
		os.Exit(1)
	}

	// Initialize OCIS client with configuration from config.yaml only
	cfg := docs.Config{
		Host:     config.String("ocis.host"),
		Username: config.String("ocis.username"),
		Password: config.String("ocis.password"),
	}

	fmt.Printf("🔗 Connecting to OCIS: %s\n", cfg.Host)
	fmt.Printf("👤 Username: %s\n", cfg.Username)

	client := docs.New(cfg)
	provider := &provider{
		client:      client,
		config:      config,
		graphApi:    client.GraphAPI,
		webdavApi:   client.WebdavAPI,
		graphApiCtx: client.GraphAPICtx,
	}

	// Run migration
	fmt.Printf("📂 Source path: %s\n", *sourcePath)
	if *dryRun {
		fmt.Println("🔍 DRY RUN MODE - No actual changes will be made")
	}

	RunMigration(provider)
}

// showHelp displays usage information
func showHelp() {
	fmt.Println("OCIS Migration Tool")
	fmt.Println("==================")
	fmt.Println("")
	fmt.Println("This tool migrates user and site data from Alfresco export to OCIS platform.")
	fmt.Println("It processes user directories from 'Company Home/User Homes' and site directories")
	fmt.Println("from 'Company Home/Sites', creating corresponding user drives and site drives in OCIS")
	fmt.Println("with proper permissions.")
	fmt.Println("")
	fmt.Println("Usage (run):")
	fmt.Println("  go run . [options]")
	fmt.Println("Usage (build):")
	fmt.Println("  CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -o migration .")
	fmt.Println("")
	fmt.Println("Options:")
	flag.PrintDefaults()
	fmt.Println("")
	fmt.Println("Examples (using of build app migration):")
	fmt.Println("  # Dry run user migration")
	fmt.Println("  migration -dry-run")
	fmt.Println("")
	fmt.Println("  # Real user migration with custom batch size")
	fmt.Println("  migration -batch-size 5")
	fmt.Println("")
	fmt.Println("  # User migration with custom source path")
	fmt.Println("  migration -source '/path/to/export/Company Home/User Homes'")
	fmt.Println("")
	fmt.Println("  # Site migration with custom source path")
	fmt.Println("  migration -source '/path/to/export/Company Home/Sites'")
	fmt.Println("")
	fmt.Println("  # Site migration with custom config file")
	fmt.Println("  migration -config '/path/to/config.site.yaml'")
	fmt.Println("")
	fmt.Println("Configuration:")
	fmt.Println("  The tool uses the existing config.yaml file for all settings including OCIS, GitLab connections.")
	fmt.Println("  Add a 'migration' section to config.yaml for migration settings.")
	fmt.Println("  Add an 'ocis' section to config.yaml with 'host', 'username', and 'password' fields.")
	fmt.Println("  Add an 'gitlab' section to config.yaml with 'host', 'basic_auth_base64', and 'private_token' fields.")
	fmt.Println("")
	fmt.Println("Migration Process is depended to selected entity.")
	fmt.Println("Migration Process for user entity:")
	fmt.Println("  1. Scans user directories in the source path")
	fmt.Println("  2. Searches for corresponding OCIS users")
	fmt.Println("  3. Creates user drives with configured naming pattern")
	fmt.Println("  4. Sets up permissions based on user groups")
	fmt.Println("  5. Creates directory structure from configuration")
	fmt.Println("  6. Migrates files and directories recursively")
	fmt.Println("  7. Applies directory-specific permissions")
	fmt.Println("")
	fmt.Println("Migration Process for site entity:")
	fmt.Println("  1. Scans site directories in the source path")
	fmt.Println("  2. Determines site type from GitLab project topics (with fallback)")
	fmt.Println("  3. Creates site drives with GitLab-derived naming (sitename::kind)")
	fmt.Println("  4. Sets up permissions for groups and individual members")
	fmt.Println("  5. Creates site-type-specific directory structure from configuration")
	fmt.Println("  6. Migrates files and directories recursively")
	fmt.Println("  7. Invites individual GitLab project members to site drives")
	fmt.Println("  8. Applies directory-specific permissions")
}
