package main

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/davecgh/go-spew/spew"
	libregraph "github.com/owncloud/libre-graph-api-go"
)

// Drive and Space management functions extracted from main.go

// myDrivesGetOrCreate gets an existing drive or creates a new one
func (p *provider) myDrivesGetOrCreate(value string, create bool) *libregraph.Drive {
	drive := p.myDrivesGetBy("Name", value)
	if drive == nil && create {
		drive = p.myDrivesCreateDrive(value, "project")
	}

	return drive
}

// myDrivesCreateDrive creates a new drive
func (p *provider) myDrivesCreateDrive(name, driveType string) *libregraph.Drive {
	d := *libregraph.NewDrive(name)
	d.DriveType = &driveType
	drive, _, _ := p.graphApi.DrivesApi.
		CreateDrive(p.graphApiCtx).
		Drive(d).
		Execute()

	return drive
}

// deleteDrive deletes a drive
func (p *provider) deleteDrive(drive *libregraph.Drive) error {
	_, err := p.graphApi.DrivesApi.
		DeleteDrive(p.graphApiCtx, drive.GetId()).
		Execute()
	if err != nil {
		spew.Dump("Failed to delete drive:", drive.GetId(), err)
		return err
	}

	return nil
}

// disableDrive disables a drive by deleting it
func (p *provider) disableDrive(drive *libregraph.Drive) {
	p.deleteDrive(drive)
}

// purgeDrive permanently deletes a drive
func (p *provider) purgeDrive(drive *libregraph.Drive) error {
	p.addHeader("Purge", "T")
	err := p.deleteDrive(drive)
	p.removeHeader("Purge")
	return err
}

// updateDrive updates a drive with new information
func (p *provider) updateDrive(drive *libregraph.Drive, driveUpdate *libregraph.DriveUpdate) (*libregraph.Drive, error) {
	updatedDrive, _, err := p.graphApi.DrivesApi.
		UpdateDrive(p.graphApiCtx, drive.GetId()).
		DriveUpdate(*driveUpdate).
		Execute()
	if err != nil {
		spew.Dump("Failed to update drive:", drive.GetId(), err)
		return nil, err
	}

	return updatedDrive, nil
}

// updateDriveName updates the name of a drive
func (p *provider) updateDriveName(drive *libregraph.Drive, name string) error {
	driveUpdate := libregraph.NewDriveUpdate()
	driveUpdate.SetName(name)
	_, err := p.updateDrive(drive, driveUpdate)

	return err
}

// enableDrive restores a disabled drive
func (p *provider) enableDrive(drive *libregraph.Drive) {
	p.addHeader("Restore", "T")
	p.updateDriveName(drive, drive.GetName())
	p.removeHeader("Restore")
}

// myDrivesGetBy finds a drive by a specific field and value
func (p *provider) myDrivesGetBy(field, value string) *libregraph.Drive {
	if drives, err := p.listMyDrives("project"); err == nil {
		return collectionOfDrivesGetBy(drives, field, value)
	}

	return nil
}

// listMyDrives lists drives of a specific type
func (p *provider) listMyDrives(driveType string) (*libregraph.CollectionOfDrives, error) {
	filter := ""
	if driveType != "" {
		filter = fmt.Sprintf("driveType eq '%s'", driveType)
	}
	drives, _, err := p.graphApi.MeDrivesApi.
		ListMyDrives(p.graphApiCtx).
		Filter(filter).
		Execute()

	return drives, err
}

// getDrive gets a drive by its ID
func (p *provider) getDrive(driveId string) (*libregraph.Drive, error) {
	drive, _, err := p.graphApi.DrivesApi.
		GetDrive(p.graphApiCtx, driveId).
		Execute()
	if err != nil {
		spew.Dump("Failed to get drive:", driveId, err)
	}

	return drive, err
}

// getSpaceName formats and returns space name based on configuration
func (p *provider) getSpaceName(s *Space) string {
	spaceNameFormat := p.config.String("share.spaceNameFormat")
	spaceName := strings.Split(s.Name, "::")[0]
	if spaceNameFormat != "" {
		spaceName = fmt.Sprintf(spaceNameFormat, spaceName)
	}

	return spaceName
}

// getSpaceType extracts space type from space name
func (p *provider) getSpaceType(s *Space) string {
	parts := strings.Split(s.Name, "::")
	if len(parts) > 1 {
		return parts[1]
	}

	return ""
}

// getSpacePath returns the WebDAV path for a space
func (p *provider) getSpacePath(s *Space) string {
	p.initSpace(s, true)

	return fmt.Sprintf("/spaces/%s", s.Id)
}

// initSpace initializes a space by creating or getting its drive
func (p *provider) initSpace(s *Space, create bool) {
	if s.Id == s.Name || s.Id == "" {
		drive := p.myDrivesGetOrCreate(p.getSpaceName(s), create)
		s.Id = drive.GetId()
	}
}

// initSpaceByName creates and initializes a space by name
func (p *provider) initSpaceByName(name string, userSpace bool, create bool) *Space {
	s := &Space{Id: name, Name: name, UserSpace: userSpace}
	p.initSpace(s, create)

	return s
}

// getDriveBySpace gets the drive associated with a space
func (p *provider) getDriveBySpace(s *Space) *libregraph.Drive {
	p.initSpace(s, true)
	drive, _ := p.getDrive(s.Id)
	return drive
}

// getDriveBySpaceName gets a drive by space name
func (p *provider) getDriveBySpaceName(name string, userSpace bool, create bool) *libregraph.Drive {
	s := p.initSpaceByName(name, userSpace, create)
	if s.Id != s.Name && s.Id != "" {
		drive, _ := p.getDrive(s.Id)
		return drive
	}

	return nil
}

// collectionOfDrivesGetBy finds a drive in a collection by field and value
func collectionOfDrivesGetBy(collection *libregraph.CollectionOfDrives, field, value string) *libregraph.Drive {
	for _, drive := range collection.GetValue() {
		v := reflect.ValueOf(drive)
		if v.Kind() == reflect.Struct {
			f := v.FieldByName(field)
			if f.IsValid() && f.Kind() == reflect.String && f.String() == value {
				return &drive
			}
		}
	}

	return nil
}

// stringToPointer converts string to pointer
func stringToPointer(s string) *string { return &s }

// collectionOfDrivesHas checks if a collection contains a drive with specific key-value
func collectionOfDrivesHas(collection *libregraph.CollectionOfDrives, key string, value string) bool {
	for _, drive := range collection.GetValue() {
		switch key {
		case "Name":
			if drive.Name == value {
				return true
			}
		case "DriveType":
			if drive.DriveType != nil && *drive.DriveType == value {
				return true
			}
		case "Id":
			if drive.Id != nil && *drive.Id == value {
				return true
			}
		case "DriveAlias":
			if drive.DriveAlias != nil && *drive.DriveAlias == value {
				return true
			}
		default:
			// Unknown key, skip.
		}
	}

	return false
}

func (p *provider) addHeader(key string, value string) {
	configuration := p.graphApi.GetConfig()
	if configuration.DefaultHeader == nil {
		configuration.DefaultHeader = make(map[string]string)
	}
	configuration.AddDefaultHeader(key, value)
}

func (p *provider) removeHeader(key string) {
	configuration := p.graphApi.GetConfig()
	if configuration.DefaultHeader != nil {
		delete(configuration.DefaultHeader, key)
	}
}
