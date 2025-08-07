package main

import (
	"testing"
)

func TestNewGitLabClient(t *testing.T) {
	client := NewGitLabClient("", "test-token")

	if client.BaseURL != "https://gitlab.com/api/v4" {
		t.Errorf("Expected default BaseURL to be 'https://gitlab.com/api/v4', got '%s'", client.BaseURL)
	}

	if client.AccessToken != "test-token" {
		t.Errorf("Expected AccessToken to be 'test-token', got '%s'", client.AccessToken)
	}
}

func TestNewGitLabClientWithCustomURL(t *testing.T) {
	customURL := "https://gitlab.example.com/api/v4"
	client := NewGitLabClient(customURL, "test-token")

	if client.BaseURL != customURL {
		t.Errorf("Expected BaseURL to be '%s', got '%s'", customURL, client.BaseURL)
	}
}

func TestNewMCPServer(t *testing.T) {
	client := NewGitLabClient("", "test-token")
	server := NewMCPServer(client)

	if server.gitlabClient != client {
		t.Error("Expected MCP server to have the GitLab client")
	}
}

func TestListTools(t *testing.T) {
	client := NewGitLabClient("", "test-token")
	server := NewMCPServer(client)

	response := server.listTools()

	expectedTools := []string{
		"create_or_update_file",
		"search_repositories",
		"create_repository",
		"get_file_contents",
		"push_files",
		"create_issue",
		"create_merge_request",
		"fork_repository",
		"create_branch",
	}

	if len(response.Tools) != len(expectedTools) {
		t.Errorf("Expected %d tools, got %d", len(expectedTools), len(response.Tools))
	}

	for i, tool := range response.Tools {
		if tool.Name != expectedTools[i] {
			t.Errorf("Expected tool %d to be '%s', got '%s'", i, expectedTools[i], tool.Name)
		}

		if tool.Description == "" {
			t.Errorf("Tool '%s' should have a description", tool.Name)
		}

		if tool.InputSchema == nil {
			t.Errorf("Tool '%s' should have an input schema", tool.Name)
		}
	}
}
