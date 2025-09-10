package main

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"

	"github.com/davecgh/go-spew/spew"
	webdav "github.com/studio-b12/gowebdav"
)

// File management functions extracted from main.go

// addFile adds a file to a space using WebDAV
func (p *provider) addFile(f *File, recursive bool) error {
	spacePath := p.getSpacePath(f.Space)
	if f.D() {
		if err := p.webdavApi.Mkdir(fmt.Sprintf("%s/%s", spacePath, f.URL.Location()), 0644); err != nil {
			return err
		}
		if recursive {
			for _, child := range f.Childs {
				if err := p.addFile(child, true); err != nil {
					return err
				}
			}
		}
	} else {
		if err := p.webdavApi.Write(fmt.Sprintf("%s/%s", spacePath, f.URL.Location()), f.Content, 0644); err != nil {
			return err
		}
	}

	return nil
}

// removeFile removes a file from a space using WebDAV
func (p *provider) removeFile(f *File) error {
	spacePath := p.getSpacePath(f.Space)
	return p.webdavApi.RemoveAll(fmt.Sprintf("%s/%s", spacePath, f.URL.Location()))
}

// getSpaceFiles gets all files in a space
func (p *provider) getSpaceFiles(s *Space) ([]webdav.FileInfo, error) {
	spacePath := p.getSpacePath(s)
	defaultProps := []string{}
	files, err := p.webdavApi.ReadDirWithProps(spacePath, defaultProps)
	if err != nil {
		spew.Dump("Failed to read space dir:", spacePath, err)
	}

	return files, err
}

// getDriveItemId extracts the item ID from WebDAV file info
func (p *provider) getDriveItemId(file webdav.FileInfo) (string, bool) {
	if props, ok := file.Sys().(webdav.Props); ok {
		itemId := props.GetString(xml.Name{Space: "http://owncloud.org/ns", Local: "id"})
		// spew.Dump(file.Name(), "itemId:", itemId)
		return itemId, true
	} else {
		spew.Dump("Failed to get itemId for file:", file.Sys(), ok)
	}

	return "", false
}

// NewURL creates a new URL for a space location
func NewURL(s *Space, location string) *URL {
	u, err := NewURLWithErr(s, location)
	if err != nil {
		panic(err)
	}
	return u
}

// NewURLWithErr creates a new URL for a space location with error handling
func NewURLWithErr(s *Space, location string) (*URL, error) {
	u, err := url.Parse(fmt.Sprintf("space://site/%s/%s", s.Id, sanitizePath(location)))
	if err != nil {
		return nil, err
	}
	return &URL{u}, nil
}

// Namespace returns the URL namespace
func (u *URL) Namespace() string {
	return u.Hostname()
}

// Location returns the location path within the space
func (u *URL) Location() string {
	return strings.TrimPrefix(u.Path, "/"+u.SpaceName()+"/")
}

// SpaceName returns the space name from the URL
func (u *URL) SpaceName() string {
	return strings.Split(strings.TrimPrefix(u.String(), u.Scheme+"://"+u.Namespace()+"/"), "/")[0]
}

// sanitizePath sanitizes a location path for URL usage
func sanitizePath(location string) string {
	return url.PathEscape(strings.Trim(strings.TrimPrefix(location, "./"), "/"))
}

// getInitiativeURI gets the initiative URI for a space
func (p *provider) getInitiativeURI(s *Space) (*url.URL, error) {
	return url.Parse(fmt.Sprintf(p.config.String("share.spaceURIFormat"), strings.Replace(p.getSpaceName(s), " ", "-", -1)))
}

// FindDirByName finds a directory by name in a slice of directories
func FindDirByName(dirs []Directory, name string) *Directory {
	for _, dir := range dirs {
		if dir.Name == name {
			return &dir
		}
	}

	return nil
}
