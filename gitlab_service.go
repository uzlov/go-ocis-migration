package main

import (
	"fmt"

	"github.com/knadh/koanf/v2"
)

// getSiteKindFromGitLab retrieves the site kind from GitLab project topics
func (p *provider) getSiteKindFromGitLab(siteName string) (string, error) {
	// Check if GitLab is configured
	if !p.config.Exists("gitlab") {
		return "", fmt.Errorf("GitLab configuration not found")
	}

	// Load GitLab configuration
	var gitlabConfig GitLabConfig
	if err := p.config.UnmarshalWithConf("gitlab", &gitlabConfig, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
		return "", fmt.Errorf("failed to load GitLab config: %v", err)
	}

	// Validate GitLab configuration
	if gitlabConfig.Host == "" || gitlabConfig.BasicAuthBase64 == "" || gitlabConfig.PrivateToken == "" {
		return "", fmt.Errorf("GitLab host or basic_auth_base64 or private_token not configured")
	}

	// Create GitLab client
	client := NewGitLabClient(gitlabConfig)

	// Get site kind from GitLab
	kind, err := client.GetSiteKind(siteName)
	if err != nil {
		return "", fmt.Errorf("failed to get site kind from GitLab: %v", err)
	}

	fmt.Printf("   ✅ Found GitLab project '%s' with kind: %s\n", siteName, kind)
	return kind, nil
}

// getSiteMembersAndKindFromGitLab retrieves both site members and kind from GitLab
func (p *provider) getSiteMembersAndKindFromGitLab(siteName string) (Users, string, error) {
	// Check if GitLab is configured
	if !p.config.Exists("gitlab") {
		return nil, "", fmt.Errorf("GitLab configuration not found")
	}

	// Load GitLab configuration
	var gitlabConfig GitLabConfig
	if err := p.config.UnmarshalWithConf("gitlab", &gitlabConfig, koanf.UnmarshalConf{Tag: "koanf"}); err != nil {
		return nil, "", fmt.Errorf("failed to load GitLab config: %v", err)
	}

	// Validate GitLab configuration
	if gitlabConfig.Host == "" || gitlabConfig.BasicAuthBase64 == "" || gitlabConfig.PrivateToken == "" {
		return nil, "", fmt.Errorf("GitLab host or basic_auth_base64 or private_token not configured")
	}

	// Create GitLab client
	client := NewGitLabClient(gitlabConfig)

	// Get site members and kind from GitLab
	members, kind, err := client.GetSiteMembersAndKind(siteName)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get site info from GitLab: %v", err)
	}

	fmt.Printf("   ✅ Found GitLab project '%s' with kind: %s and %d members\n", siteName, kind, len(members))
	return members, kind, nil
}

// getSiteKindWithFallback tries to get site kind from GitLab with fallback to default
func (p *provider) getSiteKindWithFallback(siteName string) string {
	// Try to get kind from GitLab
	kind, err := p.getSiteKindFromGitLab(siteName)
	if err != nil {
		fmt.Printf("   ⚠️  GitLab lookup failed for '%s': %v\n", siteName, err)
		fmt.Printf("   📋 Falling back to default empty kind\n")
		return ""
	}

	return kind
}

// getSiteMembersAndKindWithFallback tries to get both members and kind with fallbacks
func (p *provider) getSiteMembersAndKindWithFallback(siteName string) (Users, string) {
	// Try to get members and kind from GitLab
	members, kind, err := p.getSiteMembersAndKindFromGitLab(siteName)
	if err != nil {
		fmt.Printf("   ⚠️  GitLab members lookup failed for '%s': %v\n", siteName, err)
		fmt.Printf("   📋 Falling back to default empty kind, no individual members\n")
		return nil, ""
	}

	return members, kind
}
