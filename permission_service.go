package main

import (
	"github.com/davecgh/go-spew/spew"
	libregraph "github.com/owncloud/libre-graph-api-go"
	webdav "github.com/studio-b12/gowebdav"
)

// Permission management functions for drive items
func (p *provider) cleanPermissionsOfDriveItem(
	drive *libregraph.Drive,
	itemId string,
	user *libregraph.User,
	permissionsPerGroups PermissionsPerGroups,
) {
	// Get list of all permissions on the drive item.
	if permissions, _, err := p.graphApi.DrivesPermissionsApi.
		ListPermissions(p.graphApiCtx, drive.GetId(), itemId).
		Execute(); err == nil {
		// spew.Dump("Item permissions:", permissions)

		for _, permission := range permissions.GetValue() {
			// Check for user match.
			if permission.GrantedToV2.User != nil && *permission.GrantedToV2.User.Id == user.GetId() {
				if _, err := p.graphApi.DrivesPermissionsApi.
					DeletePermission(p.graphApiCtx, drive.GetId(), itemId, permission.GetId()).
					Execute(); err != nil {
					spew.Dump("Failed to delete user permission from item:", permission.GetId(), err)
				}
			}
			// Check for group match.
			if permission.GrantedToV2.Group != nil {
				if _, ok := permissionsPerGroups[permission.GrantedToV2.Group.DisplayName]; ok {
					if _, err := p.graphApi.DrivesPermissionsApi.
						DeletePermission(p.graphApiCtx, drive.GetId(), itemId, permission.GetId()).
						Execute(); err != nil {
						spew.Dump("Failed to delete group permission from item:", permission.GetId(), err)
					}
				}
			}
		}
	}
}

func (p *provider) cleanAllPermissionsOfDriveItem(
	drive *libregraph.Drive,
	itemId string,
) {
	// Get list of all permissions on the drive item.
	if permissions, _, err := p.graphApi.DrivesPermissionsApi.
		ListPermissions(p.graphApiCtx, drive.GetId(), itemId).
		Execute(); err == nil {
		// spew.Dump("Item permissions:", permissions)

		for _, permission := range permissions.GetValue() {
			if _, err := p.graphApi.DrivesPermissionsApi.
				DeletePermission(p.graphApiCtx, drive.GetId(), itemId, permission.GetId()).
				Execute(); err != nil {
				spew.Dump("Failed to delete permission from item:", permission.GetId(), err)
			}
		}
	}
}

func (p *provider) cleanPermissionsOfDriveFile(
	drive *libregraph.Drive,
	file webdav.FileInfo,
	user *libregraph.User,
	permissionsPerGroups PermissionsPerGroups,
) {
	if itemId, ok := p.getDriveItemId(file); ok {
		p.cleanPermissionsOfDriveItem(drive, itemId, user, permissionsPerGroups)
	}
}

func (p *provider) cleanAllPermissionsOfDriveFile(
	drive *libregraph.Drive,
	file webdav.FileInfo,
) {
	if itemId, ok := p.getDriveItemId(file); ok {
		p.cleanAllPermissionsOfDriveItem(drive, itemId)
	}
}

// Invitation functions for groups and users to drive files/items
func (p *provider) inviteGroupsToDriveFile(
	drive *libregraph.Drive,
	file webdav.FileInfo,
	groups *libregraph.CollectionOfGroup,
	permissionsPerGroups PermissionsPerGroups,
) {
	if itemId, ok := p.getDriveItemId(file); ok {
		p.inviteGroupsToDriveItem(drive, itemId, groups, permissionsPerGroups)
	}
}

func (p *provider) inviteGroupsToDriveItem(
	drive *libregraph.Drive,
	itemId string,
	groups *libregraph.CollectionOfGroup,
	permissionsPerGroups PermissionsPerGroups,
) {
	for _, group := range groups.GetValue() {
		if permissionKey, ok := permissionsPerGroups[*group.DisplayName]; ok {
			if driveItemInvite := p.createDriveItemInviteByPermissionKey(group.GetId(), "group", permissionKey); driveItemInvite != nil {
				// Invite group to the specific drive item.
				if _, _, err := p.graphApi.DrivesPermissionsApi.
					Invite(p.graphApiCtx, drive.GetId(), itemId).
					DriveItemInvite(*driveItemInvite).
					Execute(); err != nil {
					spew.Dump("Failed to invite group to drive item:", group.GetId(), itemId, err)
				}
			}
		}
	}
}

func (p *provider) inviteUserToDriveFile(
	drive *libregraph.Drive,
	file webdav.FileInfo,
	user *libregraph.User,
	permissionKey string,
) {
	if itemId, ok := p.getDriveItemId(file); ok {
		p.inviteUserToDriveItem(drive, itemId, user, permissionKey)
	}
}

func (p *provider) inviteUserToDriveItem(
	drive *libregraph.Drive,
	itemId string,
	user *libregraph.User,
	permissionKey string,
) {
	if driveItemInvite := p.createDriveItemInviteByPermissionKey(user.GetId(), "user", permissionKey); driveItemInvite != nil {
		// Invite user to the specific drive item.
		if _, _, err := p.graphApi.DrivesPermissionsApi.
			Invite(p.graphApiCtx, drive.GetId(), itemId).
			DriveItemInvite(*driveItemInvite).
			Execute(); err != nil {
			spew.Dump("Failed to invite user to drive item:", user.GetId(), itemId, err)
		}
	}
}

// Drive-level permission functions
func (p *provider) inviteUserToDrive(drive *libregraph.Drive, user *libregraph.User, permissionKey string) {
	if driveItemInvite := p.createDriveItemInviteByPermissionKey(user.GetId(), "user", permissionKey); driveItemInvite != nil {
		// Invite user to the drive.
		if _, _, err := p.graphApi.DrivesRootApi.
			InviteSpaceRoot(p.graphApiCtx, drive.GetId()).
			DriveItemInvite(*driveItemInvite).
			Execute(); err != nil {
			spew.Dump("Failed to invite user to drive:", user.GetId(), err)
		}
	}
}

func (p *provider) inviteGroupsToDrive(drive *libregraph.Drive, groups *libregraph.CollectionOfGroup, permissionsPerGroups PermissionsPerGroups) {
	for _, group := range groups.GetValue() {
		if permissionKey, ok := permissionsPerGroups[*group.DisplayName]; ok {
			if driveItemInvite := p.createDriveItemInviteByPermissionKey(group.GetId(), "group", permissionKey); driveItemInvite != nil {
				// Invite group to the drive.
				if _, _, err := p.graphApi.DrivesRootApi.
					InviteSpaceRoot(p.graphApiCtx, drive.GetId()).
					DriveItemInvite(*driveItemInvite).
					Execute(); err != nil {
					spew.Dump("Failed to invite group to drive:", group.GetId(), err)
				}
			}
		}
	}
}

func (p *provider) cleanPermissionsOfDrive(
	drive *libregraph.Drive,
	user *libregraph.User,
	permissionsPerGroups PermissionsPerGroups,
) {
	// Get list all permissions on the drive root.
	if permissions, _, err := p.graphApi.DrivesRootApi.
		ListPermissionsSpaceRoot(p.graphApiCtx, drive.GetId()).
		Execute(); err == nil {
		// spew.Dump("permissions:", permissions)

		for _, permission := range permissions.GetValue() {
			// Check for user match.
			if permission.GrantedToV2.User != nil && *permission.GrantedToV2.User.Id == user.GetId() {
				if _, err := p.graphApi.DrivesRootApi.
					DeletePermissionSpaceRoot(p.graphApiCtx, drive.GetId(), permission.GetId()).
					Execute(); err != nil {
					spew.Dump("Failed to delete user permission:", permission.GetId(), err)
				}
			}
			// Check for group match.
			if permission.GrantedToV2.Group != nil {
				if _, ok := permissionsPerGroups[permission.GrantedToV2.Group.DisplayName]; ok {
					if _, err := p.graphApi.DrivesRootApi.
						DeletePermissionSpaceRoot(p.graphApiCtx, drive.GetId(), permission.GetId()).
						Execute(); err != nil {
						spew.Dump("Failed to delete group permission:", permission.GetId(), err)
					}
				}
			}
		}
	}
}

func (p *provider) cleanAllPermissionsOfDrive(
	drive *libregraph.Drive,
) {
	// Get list all permissions on the drive root.
	if permissions, _, err := p.graphApi.DrivesRootApi.
		ListPermissionsSpaceRoot(p.graphApiCtx, drive.GetId()).
		Execute(); err == nil {
		// spew.Dump("permissions:", permissions)
		// Clean all Permissions
		for _, permission := range permissions.GetValue() {
			if _, err := p.graphApi.DrivesRootApi.
				DeletePermissionSpaceRoot(p.graphApiCtx, drive.GetId(), permission.GetId()).
				Execute(); err != nil {
				spew.Dump("Failed to delete permission:", permission.GetId(), err)
			}
		}
	}
}

func (p *provider) refreshPermissionsOfDriveForUsers(drive *libregraph.Drive, collection *libregraph.CollectionOfUser) {
	userList := make(map[string]bool)
	for _, user := range collection.GetValue() {
		userList[user.GetId()] = true
	}

	spacePermission := p.config.String("share.spacePermission")
	roleId, ok := p.getPermissionRoleByKey(spacePermission)

	if ok {
		if permissions, _, err := p.graphApi.DrivesRootApi.
			ListPermissionsSpaceRoot(p.graphApiCtx, drive.GetId()).
			Execute(); err == nil {
			for _, permission := range permissions.GetValue() {
				if permission.GrantedToV2.User != nil {
					userId := permission.GrantedToV2.User.GetId()
					if _, ok := userList[userId]; !ok {
						// User not in the list, delete permission
						if _, err := p.graphApi.DrivesRootApi.
							DeletePermissionSpaceRoot(p.graphApiCtx, drive.GetId(), permission.GetId()).
							Execute(); err != nil {
							spew.Dump("Failed to delete user permission:", permission.GetId(), err)
						}
					} else {
						// User is in the list, check role
						if !Exists(permission.GetRoles(), roleId) {
							// Role is not correct, delete permission.
							if _, err := p.graphApi.DrivesRootApi.
								DeletePermissionSpaceRoot(p.graphApiCtx, drive.GetId(), permission.GetId()).
								Execute(); err != nil {
								spew.Dump("Failed to delete user permission due to incorrect role:", permission.GetId(), err)
							}
						} else {
							// User has correct permission, remove from list to add
							delete(userList, userId)
						}
					}
				}
			}
		}

		// Add permissions for remaining users in the list
		for userId := range userList {
			p.inviteUserToDrive(drive, &libregraph.User{Id: &userId}, spacePermission)
		}
	}
}

// Permission role and invite creation functions
func (p *provider) getPermissionRoleByKey(permissionKey string) (string, bool) {
	shareOwncloudOcisRoles := p.config.StringMap("share.shareOwncloudOcisRoles")
	// Get role Id with the specified permission key.
	roleId, ok := shareOwncloudOcisRoles[permissionKey]
	if !ok {
		spew.Dump("Unknown permission:", permissionKey)
	}

	return roleId, ok
}

func (p *provider) createDriveItemInviteByPermissionKey(objectID, recipientType, permissionKey string) *libregraph.DriveItemInvite {
	// Create drive item invite for the recipient with the specified permission key.
	roleId, ok := p.getPermissionRoleByKey(permissionKey)
	if !ok {
		return nil
	}
	driveItemInvite := createDriveItemInvite(objectID, recipientType, roleId)
	// spew.Dump(driveItemInvite)

	return &driveItemInvite
}

func createDriveItemInvite(objectID, recipientType, roleId string) libregraph.DriveItemInvite {
	// Create recipient.
	recipient := libregraph.DriveRecipient{
		ObjectId: &objectID,
	}
	recipient.SetLibreGraphRecipientType(recipientType)
	// Create invite.
	driveItemInvite := *libregraph.NewDriveItemInvite()
	// Set recipients (as slice of Recipient).
	driveItemInvite.SetRecipients([]libregraph.DriveRecipient{recipient})
	// Set roles.
	driveItemInvite.SetRoles([]string{roleId})

	return driveItemInvite
}
