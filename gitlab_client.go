package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GitLabClient handles GitLab API interactions
type GitLabClient struct {
	BaseURL         string
	BasicAuthBase64 string
	PrivateToken    string
	Client          *http.Client
	Config          GitLabConfig
}

// GitLabProject represents a GitLab project response
type GitLabProject struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Topics []string `json:"topics"`
}

// GitLabMember represents a GitLab project member
type GitLabMember struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	State       string `json:"state"`
	AccessLevel int    `json:"access_level"`
}

// NewGitLabClient creates a new GitLab API client
func NewGitLabClient(config GitLabConfig) *GitLabClient {
	return &GitLabClient{
		BaseURL:         strings.TrimSuffix(config.Host, "/"),
		BasicAuthBase64: config.BasicAuthBase64,
		PrivateToken:    config.PrivateToken,
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
		Config: config,
	}
}

// SearchProjects searches for projects by name
func (c *GitLabClient) SearchProjects(siteName string) ([]GitLabProject, error) {
	// Construct the API URL
	apiURL := fmt.Sprintf("%s/api/v4/projects", c.BaseURL)

	// Add query parameters
	params := url.Values{}
	params.Add("search", siteName)
	params.Add("simple", "true") // Get simplified project info

	fullURL := fmt.Sprintf("%s?%s", apiURL, params.Encode())

	// Create the request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", "Basic "+c.BasicAuthBase64)
	req.Header.Set("Private-Token", c.PrivateToken)
	req.Header.Set("Content-Type", "application/json")

	// Execute the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitLab API returned status %d", resp.StatusCode)
	}

	// Parse the response
	var projects []GitLabProject
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return projects, nil
}

// FindProjectByExactName finds a project with exact name match (case-insensitive)
func (c *GitLabClient) FindProjectByExactName(siteName string) (*GitLabProject, error) {
	projects, err := c.SearchProjects(siteName)
	if err != nil {
		return nil, err
	}

	// Find exact match (case-insensitive)
	for _, project := range projects {
		if strings.EqualFold(project.Name, siteName) {
			return &project, nil
		}
	}

	return nil, fmt.Errorf("project not found: %s", siteName)
}

// ExtractKindFromTopics extracts the kind from project topics
// Looks for topics starting with "kind." and returns the part after the dot
func (c *GitLabClient) ExtractKindFromTopics(topics []string) string {
	for _, topic := range topics {
		if strings.HasPrefix(strings.ToLower(topic), "kind.") {
			parts := strings.Split(topic, ".")
			if len(parts) >= 2 && parts[1] != "" {
				return parts[1]
			}
		}
	}
	return ""
}

// GetSiteKind gets the site kind from GitLab project topics
func (c *GitLabClient) GetSiteKind(siteName string) (string, error) {
	project, err := c.FindProjectByExactName(siteName)
	if err != nil {
		return "", err
	}

	kind := c.ExtractKindFromTopics(project.Topics)
	if kind == "" {
		return "", fmt.Errorf("no kind topic found for project: %s", siteName)
	}

	return kind, nil
}

// GetProjectMembers retrieves all members of a GitLab project
func (c *GitLabClient) GetProjectMembers(projectID int) ([]GitLabMember, error) {
	// Construct the API URL
	apiURL := fmt.Sprintf("%s/api/v4/projects/%d/members", c.BaseURL, projectID)

	// Add query parameters for pagination (get all members)
	params := url.Values{}
	params.Add("per_page", "100") // Maximum per page

	fullURL := fmt.Sprintf("%s?%s", apiURL, params.Encode())

	// Create the request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", "Basic "+c.BasicAuthBase64)
	req.Header.Set("Private-Token", c.PrivateToken)
	req.Header.Set("Content-Type", "application/json")

	// Execute the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitLab API returned status %d", resp.StatusCode)
	}

	// Parse the response
	var members []GitLabMember
	if err := json.NewDecoder(resp.Body).Decode(&members); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return members, nil
}

// GetActiveProjectMembers retrieves active members as Users with minimum access level
func (c *GitLabClient) GetActiveProjectMembers(projectID int) (Users, error) {
	if !c.Config.IncludeMembers {
		return nil, nil
	}

	members, err := c.GetProjectMembers(projectID)
	if err != nil {
		return nil, err
	}

	var activeUsers Users
	for _, member := range members {
		// Filter by state (active) and access level
		if member.State == "active" {
			user := User{
				Login: member.Username,
			}
			activeUsers = append(activeUsers, user)
		}
	}

	return activeUsers, nil
}

// GetSiteMembersAndKind retrieves both site kind and active members from GitLab
func (c *GitLabClient) GetSiteMembersAndKind(siteName string) (Users, string, error) {
	project, err := c.FindProjectByExactName(siteName)
	if err != nil {
		return nil, "", err
	}

	// Get kind from topics
	kind := c.ExtractKindFromTopics(project.Topics)

	// Get active members
	members, err := c.GetActiveProjectMembers(project.ID)
	if err != nil {
		// Return kind even if members retrieval fails
		return nil, kind, fmt.Errorf("failed to get project members: %v", err)
	}

	return members, kind, nil
}
