package main

import (
	"context"
	"net/url"
	"reflect"

	"github.com/knadh/koanf/v2"

	libregraph "github.com/owncloud/libre-graph-api-go"
	ocisapi "github.com/skilld-labs/go-ocis-api"
	webdav "github.com/studio-b12/gowebdav"
)

type provider struct {
	client      *ocisapi.Client
	config      *koanf.Koanf
	graphApiCtx context.Context
	graphApi    *libregraph.APIClient
	webdavApi   *webdav.Client
}

type URL struct {
	*url.URL
}

type PermissionsPerGroups map[string]string

type GitLabConfig struct {
	Host            string `koanf:"host"`
	BasicAuthBase64 string `koanf:"basic_auth_base64"`
	PrivateToken    string `koanf:"private_token"`
	IncludeMembers  bool   `koanf:"include_members"`
}

type Directory struct {
	Name                 string               `koanf:"name"`
	Permission           string               `koanf:"permission,omitempty"`
	PermissionsPerGroups PermissionsPerGroups `koanf:"permissionsPerGroups,omitempty"`
}

type DirectoriesTreePerGroups map[string][]Directory

func Idx(slice interface{}, item interface{}) int {
	switch reflect.TypeOf(slice).Kind() {
	case reflect.Slice:
		s := reflect.ValueOf(slice)
		for i := 0; i < s.Len(); i++ {
			if s.Index(i).Interface() == item {
				return i
			}
		}
	}
	return -1

}

func Exists(slice interface{}, item interface{}) bool {
	return Idx(slice, item) != -1
}

type FileType int

const (
	F FileType = iota
	D
)

type File struct {
	Name    string `cl:"pk"`
	*URL    `cl:"ignored"`
	Childs  Files
	Content []byte
	Type    FileType
	Space   *Space `cl:"ignored"`
}

type Files []*File

func (f *File) F() bool { return f.Type == F }
func (f *File) D() bool { return f.Type == D }

type Space struct {
	Id        string
	Name      string `cl:"pk"`
	Files     Files
	UserSpace bool
}

type User struct {
	Login       string
	Firstname   string
	Lastname    string
	Password    string
	Email       string
	Memberships []string
	Space       Space
}

type Users []User
