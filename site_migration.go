package main

import (
	"fmt"
	"path/filepath"
)

// migrateSite migrates a single site's data
func (m *Migrator) migrateSite(sitename string) error {
	fmt.Printf("\n🏢 Migrating site: %s\n", sitename)

	siteInfo := &SourceMigrationInfo{
		Sitename:   sitename,
		SpaceName:  sitename,
		SourcePath: filepath.Join(m.config.SourcePath, sitename),
		Errors:     []string{},
	}

	// Step 1: Populate site-specific information
	if err := m.resolveSiteInfo(siteInfo); err != nil {
		m.result.SkippedSources++
		return fmt.Errorf("failed to resolve site info: %v", err)
	}

	// Step 2: Create or get site drive
	if err := m.createSiteDrive(siteInfo); err != nil {
		m.result.SkippedSources++
		return fmt.Errorf("failed to create site drive: %v", err)
	}

	// Step 3: Clean and set permissions (groups only)
	if err := m.setupDrivePermissions(siteInfo); err != nil {
		// Don't fail migration for permission errors, just log
		siteInfo.Errors = append(siteInfo.Errors, fmt.Sprintf("Permission setup failed: %v", err))
	}

	// Step 4: Create directory structure from config
	if err := m.createConfiguredDirectories(siteInfo); err != nil {
		siteInfo.Errors = append(siteInfo.Errors, fmt.Sprintf("Directory creation failed: %v", err))
	}

	// Step 5: Migrate files and directories
	if err := m.migrateSourceFiles(siteInfo); err != nil {
		siteInfo.Errors = append(siteInfo.Errors, fmt.Sprintf("File migration failed: %v", err))
	}

	m.result.ProcessedSources++

	if len(siteInfo.Errors) > 0 {
		fmt.Printf("⚠️  Site %s migrated with %d warnings\n", sitename, len(siteInfo.Errors))
		for _, errMsg := range siteInfo.Errors {
			fmt.Printf("   ⚠️  %s\n", errMsg)
		}
	} else {
		fmt.Printf("✅ Site %s migrated successfully\n", sitename)
	}

	return nil
}

// resolveSiteInfo populates site-specific information including GitLab members
func (m *Migrator) resolveSiteInfo(siteInfo *SourceMigrationInfo) error {

	// Get site kind and members from GitLab with fallback
	members, siteKind := m.provider.getSiteMembersAndKindWithFallback(siteInfo.Sitename)

	siteInfo.SiteMembers = members
	// Create space name using the GitLab-derived kind
	if siteKind != "" {
		siteInfo.SpaceName = fmt.Sprintf("%s::%s", siteInfo.Sitename, siteKind)
	}

	if len(members) > 0 {
		fmt.Printf("   ✅ Site info resolved for: %s (found %d GitLab members)\n", siteInfo.Sitename, len(members))
	} else {
		fmt.Printf("   ✅ Site info resolved for: %s (no GitLab members found)\n", siteInfo.Sitename)
	}
	return nil
}

// createSiteDrive creates or gets the site's drive with GitLab-derived kind
func (m *Migrator) createSiteDrive(siteInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would create drive for site: %s\n", siteInfo.Sitename)
		return nil
	}

	// Create space
	spaceName := siteInfo.SpaceName

	space := &Space{
		Id:        spaceName,
		Name:      spaceName,
		UserSpace: false, // Sites are not user spaces
	}

	m.provider.initSpace(space, true)
	drive := m.provider.getDriveBySpace(space)

	if drive == nil {
		return fmt.Errorf("failed to create or get drive for space: %s", spaceName)
	}

	siteInfo.Space = space
	siteInfo.Drive = drive

	fmt.Printf("   ✅ Created/Retrieved drive: %s (ID: %s)\n", drive.GetName(), drive.GetId())
	return nil
}

// inviteSiteMembers invites individual GitLab project members to the site drive
func (m *Migrator) inviteSiteMembers(siteInfo *SourceMigrationInfo) error {
	if m.config.DryRun {
		fmt.Printf("   🔍 [DRY RUN] Would invite %d site members to drive\n", len(siteInfo.SiteMembers))
		return nil
	}

	if len(siteInfo.SiteMembers) == 0 {
		fmt.Printf("   📋 No GitLab members to invite for site: %s\n", siteInfo.Sitename)
		return nil
	}

	users := m.provider.getUsersListOfMembers(siteInfo.SiteMembers)
	m.provider.refreshPermissionsOfDriveForUsers(siteInfo.Drive, users)

	// Count how many users were actually invited
	invitedCount := len(users.GetValue())
	// Calculate skipped count (members that couldn't be resolved to OCIS users)
	skippedCount := len(siteInfo.SiteMembers) - invitedCount
	fmt.Printf("   ✅ Site member invitations: %d invited, %d skipped\n", invitedCount, skippedCount)

	return nil
}
