package main

import (
	"fmt"
	"path/filepath"

	"github.com/davecgh/go-spew/spew"
	"github.com/knadh/koanf/v2"
	libregraph "github.com/owncloud/libre-graph-api-go"
)

// migrateUser migrates a single user's data
func (m *Migrator) migrateUser(username string) error {
	fmt.Printf("\n👤 Migrating user: %s\n", username)

	userInfo := &SourceMigrationInfo{
		Username:   username,
		SpaceName:  username,
		SourcePath: filepath.Join(m.config.SourcePath, username),
		Errors:     []string{},
	}

	// Step 1: Search for OCIS user
	if err := m.resolveOCISUser(userInfo); err != nil {
		m.result.SkippedSources++
		return fmt.Errorf("failed to resolve OCIS user: %v", err)
	}

	// Step 2: Create or get user drive
	if err := m.createUserDrive(userInfo); err != nil {
		m.result.SkippedSources++
		return fmt.Errorf("failed to create user drive: %v", err)
	}

	// Step 3: Clean and set permissions
	if err := m.setupDrivePermissions(userInfo); err != nil {
		// Don't fail migration for permission errors, just log
		userInfo.Errors = append(userInfo.Errors, fmt.Sprintf("Permission setup failed: %v", err))
	}

	// Step 4: Create directory structure from config
	if err := m.createConfiguredDirectories(userInfo); err != nil {
		userInfo.Errors = append(userInfo.Errors, fmt.Sprintf("Directory creation failed: %v", err))
	}

	// Step 5: Migrate files and directories
	if err := m.migrateSourceFiles(userInfo); err != nil {
		userInfo.Errors = append(userInfo.Errors, fmt.Sprintf("File migration failed: %v", err))
	}

	// Step 6: Apply directory permissions
	if err := m.applyDirectoryPermissions(userInfo); err != nil {
		userInfo.Errors = append(userInfo.Errors, fmt.Sprintf("Directory permissions failed: %v", err))
	}

	m.result.ProcessedSources++

	if len(userInfo.Errors) > 0 {
		fmt.Printf("⚠️  User %s migrated with %d warnings\n", username, len(userInfo.Errors))
		for _, errMsg := range userInfo.Errors {
			fmt.Printf("   ⚠️  %s\n", errMsg)
		}
	} else {
		fmt.Printf("✅ User %s migrated successfully\n", username)
	}

	return nil
}

// resolveOCISUser finds the corresponding OCIS user
func (m *Migrator) resolveOCISUser(userInfo *SourceMigrationInfo) error {
	// Search user by username
	user := m.provider.searchUserByAccountName(userInfo.Username)

	if user == nil {
		return fmt.Errorf("user not found in OCIS: %s", userInfo.Username)
	}

	userInfo.User = user
	fmt.Printf("   ✅ Found OCIS user: %s (%s)\n", user.GetDisplayName(), user.GetMail())

	// Get user group for space naming - search for first existing group in defaultPersonDirectoriesTree keys
	if userInfo.User.MemberOf != nil && len(userInfo.User.GetMemberOf()) > 0 {
		// Get available directory tree keys from configuration
		var availableGroupKeys []string
		if m.provider.config.Exists("share.defaultPersonDirectoriesTree") {
			var treeConfig DirectoriesTreePerGroups
			if err := m.provider.config.UnmarshalWithConf("share.defaultPersonDirectoriesTree", &treeConfig, koanf.UnmarshalConf{Tag: "configuration"}); err != nil {
				spew.Dump("Error while loading directories tree per groups from config file", err)
			}
			for key := range treeConfig {
				availableGroupKeys = append(availableGroupKeys, key)
			}
		}

		// Search for first user group that exists in configuration keys
		var matchingGroup *libregraph.Group
		for _, userGroup := range userInfo.User.GetMemberOf() {
			if userGroup.DisplayName != nil {
				groupName := *userGroup.DisplayName
				// Check if this group exists in defaultPersonDirectoriesTree keys
				for _, configKey := range availableGroupKeys {
					if groupName == configKey {
						matchingGroup = &userGroup
						fmt.Printf("   ✅ Found matching group for directory tree: %s\n", groupName)
						break
					}
				}
				if matchingGroup != nil {
					break
				}
			}
		}

		// Use the matching group for space naming pattern
		if matchingGroup != nil && matchingGroup.DisplayName != nil {
			userInfo.SpaceName = fmt.Sprintf("%s::%s", userInfo.Username, *matchingGroup.DisplayName)
		} else {
			fmt.Printf("   ⚠️  No user groups match defaultPersonDirectoriesTree keys, using default space name\n")
		}
	}

	return nil
}

// createUserDrive creates or gets the user's drive
func (m *Migrator) createUserDrive(userInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would create drive for user: %s\n", userInfo.Username)
		return nil
	}

	// Create space
	spaceName := userInfo.SpaceName

	space := &Space{
		Id:        spaceName,
		Name:      spaceName,
		UserSpace: true,
	}

	m.provider.initSpace(space, true)
	drive := m.provider.getDriveBySpace(space)

	if drive == nil {
		return fmt.Errorf("failed to create or get drive for space: %s", spaceName)
	}

	userInfo.Space = space
	userInfo.Drive = drive

	fmt.Printf("   ✅ Created/Retrieved drive: %s (ID: %s)\n", drive.GetName(), drive.GetId())
	return nil
}

// applyDirectoryPermissions applies permissions to directories based on configuration
func (m *Migrator) applyDirectoryPermissions(userInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would apply directory permissions\n")
		return nil
	}

	// Get space files to apply permissions
	files, err := m.provider.getSpaceFiles(userInfo.Space)
	if err != nil {
		return fmt.Errorf("failed to get space files: %v", err)
	}

	// Get space type and directory configuration
	spaceType := m.provider.getSpaceType(userInfo.Space)
	if spaceType == "" {
		return nil // No specific permissions to apply
	}

	var personDirectories []Directory
	configKey := fmt.Sprintf("share.defaultPersonDirectoriesTree.%s", spaceType)
	if err := m.provider.config.UnmarshalWithConf(configKey, &personDirectories, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
		return fmt.Errorf("failed to load directories config: %v", err)
	}

	// Use groups fetched during initialization
	if m.groups == nil {
		return fmt.Errorf("groups not available")
	}

	// Apply permissions to each directory
	for _, file := range files {
		if !file.IsDir() {
			continue
		}

		if dir := FindDirByName(personDirectories, file.Name()); dir != nil {
			m.provider.cleanPermissionsOfDriveFile(userInfo.Drive, file, userInfo.User, dir.PermissionsPerGroups)
			if dir.Permission != "" {
				m.provider.inviteUserToDriveFile(userInfo.Drive, file, userInfo.User, dir.Permission)
			}
			if len(dir.PermissionsPerGroups) > 0 {
				m.provider.inviteGroupsToDriveFile(userInfo.Drive, file, m.groups, dir.PermissionsPerGroups)
			}
			fmt.Printf("   🔐 Applied permissions to directory: %s\n", file.Name())
		}
	}

	return nil
}
