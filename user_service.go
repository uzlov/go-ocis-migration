package main

import (
	"reflect"
	"strconv"

	libregraph "github.com/owncloud/libre-graph-api-go"
)

// User management functions extracted from main.go

// searchUser finds a user by search term (preferably email)
func (p *provider) searchUser(search string) *libregraph.User {
	users := p.getUsersList(search)
	// spew.Dump(users)
	userList := users.GetValue()
	if len(userList) > 0 {
		return &userList[0]
	}

	return nil
}

// searchUserByAccountName finds a user by exact match of OnPremisesSamAccountName
func (p *provider) searchUserByAccountName(accountName string) *libregraph.User {
	users := p.getUsersList(accountName)
	for _, user := range users.GetValue() {
		if user.GetOnPremisesSamAccountName() == accountName {
			return &user
		}
	}
	return nil
}

// isUserMemberOf checks if a user is a member of a specific group by group display name
func (p *provider) isUserMemberOf(user *libregraph.User, groupName string) bool {
	if memberOf, ok := user.GetMemberOfOk(); ok {
		for _, group := range memberOf {
			if displayName := group.GetDisplayName(); displayName == groupName {
				return true
			}
		}
	}

	return false
}

// getUsersList retrieves a list of users with optional search and expansion
func (p *provider) getUsersList(search string) *libregraph.CollectionOfUser {
	graphApi := p.graphApi.UsersApi.
		ListUsers(p.graphApiCtx)

	if search != "" {
		graphApi = graphApi.
			Search(strconv.Quote(search))
	}

	users, _, _ := graphApi.
		Expand([]string{"memberOf"}).
		Execute()

	return users
}

// getUsersListOfMembers filters users based on a list of members
func (p *provider) getUsersListOfMembers(members Users) *libregraph.CollectionOfUser {
	usersFiltered := []libregraph.User{}
	users := p.getUsersList("")

	for _, user := range users.GetValue() {
		accountName := user.GetOnPremisesSamAccountName()
		for _, member := range members {
			if member.Login == accountName {
				usersFiltered = append(usersFiltered, user)
				break
			}
		}
	}

	collection := libregraph.CollectionOfUser{}
	collection.SetValue(usersFiltered)

	return &collection
}

// findUserBy finds a user in a collection by a specific field and value
func (p *provider) findUserBy(collection *libregraph.CollectionOfUser, field, value string) *libregraph.User {
	for _, user := range collection.GetValue() {
		v := reflect.ValueOf(user)
		if v.Kind() == reflect.Struct {
			f := v.FieldByName(field)
			if f.Kind() == reflect.Ptr {
				if !f.IsNil() && f.Elem().Kind() == reflect.String {
					if f.Elem().String() == value {
						return &user
					}
				}
			}
		}
	}

	return nil
}
