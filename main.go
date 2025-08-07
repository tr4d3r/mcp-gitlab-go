package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// GitLab API client configuration
type GitLabClient struct {
	BaseURL     string
	AccessToken string
	HTTPClient  *http.Client
}

// NewGitLabClient creates a new GitLab API client
func NewGitLabClient(baseURL, accessToken string) *GitLabClient {
	if baseURL == "" {
		baseURL = "https://gitlab.com/api/v4"
	}

	return &GitLabClient{
		BaseURL:     baseURL,
		AccessToken: accessToken,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// makeRequest performs an HTTP request to the GitLab API
func (c *GitLabClient) makeRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = strings.NewReader(string(jsonBody))
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitLab API error (%d): %s", resp.StatusCode, string(bodyBytes))
	}

	return resp, nil
}

// ForkProject forks a GitLab project
func (c *GitLabClient) ForkProject(ctx context.Context, projectID string, namespace *string) (*GitLabFork, error) {
	endpoint := fmt.Sprintf("/projects/%s/fork", url.PathEscape(projectID))
	if namespace != nil {
		endpoint += "?namespace=" + url.QueryEscape(*namespace)
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var fork GitLabFork
	if err := json.NewDecoder(resp.Body).Decode(&fork); err != nil {
		return nil, fmt.Errorf("failed to decode fork response: %w", err)
	}

	return &fork, nil
}

// CreateBranch creates a new branch in a GitLab project
func (c *GitLabClient) CreateBranch(ctx context.Context, projectID string, options CreateBranchOptions) (*GitLabReference, error) {
	endpoint := fmt.Sprintf("/projects/%s/repository/branches", url.PathEscape(projectID))

	body := map[string]string{
		"branch": options.Name,
		"ref":    options.Ref,
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var branch GitLabReference
	if err := json.NewDecoder(resp.Body).Decode(&branch); err != nil {
		return nil, fmt.Errorf("failed to decode branch response: %w", err)
	}

	return &branch, nil
}

// GetFileContents retrieves file contents from a GitLab project
func (c *GitLabClient) GetFileContents(ctx context.Context, projectID, filePath string, ref *string) (*GitLabContent, error) {
	encodedPath := url.PathEscape(filePath)
	endpoint := fmt.Sprintf("/projects/%s/repository/files/%s", url.PathEscape(projectID), encodedPath)

	params := url.Values{}
	if ref != nil {
		params.Set("ref", *ref)
	} else {
		params.Set("ref", "HEAD")
	}

	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var content GitLabFileContent
	if err := json.NewDecoder(resp.Body).Decode(&content); err != nil {
		return nil, fmt.Errorf("failed to decode file content response: %w", err)
	}

	// Decode base64 content
	if content.Content != "" {
		decoded, err := base64.StdEncoding.DecodeString(content.Content)
		if err == nil {
			content.Content = string(decoded)
		}
	}

	return &GitLabContent{FileContent: &content}, nil
}

// CreateIssue creates a new issue in a GitLab project
func (c *GitLabClient) CreateIssue(ctx context.Context, projectID string, options CreateIssueOptions) (*GitLabIssue, error) {
	endpoint := fmt.Sprintf("/projects/%s/issues", url.PathEscape(projectID))

	body := map[string]interface{}{
		"title": options.Title,
	}

	if options.Description != nil {
		body["description"] = *options.Description
	}
	if options.AssigneeIDs != nil {
		body["assignee_ids"] = options.AssigneeIDs
	}
	if options.MilestoneID != nil {
		body["milestone_id"] = *options.MilestoneID
	}
	if options.Labels != nil {
		body["labels"] = strings.Join(options.Labels, ",")
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var issue GitLabIssue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("failed to decode issue response: %w", err)
	}

	return &issue, nil
}

// CreateMergeRequest creates a new merge request in a GitLab project
func (c *GitLabClient) CreateMergeRequest(ctx context.Context, projectID string, options CreateMergeRequestOptions) (*GitLabMergeRequest, error) {
	endpoint := fmt.Sprintf("/projects/%s/merge_requests", url.PathEscape(projectID))

	body := map[string]interface{}{
		"title":         options.Title,
		"source_branch": options.SourceBranch,
		"target_branch": options.TargetBranch,
	}

	if options.Description != nil {
		body["description"] = *options.Description
	}
	if options.AllowCollaboration != nil {
		body["allow_collaboration"] = *options.AllowCollaboration
	}
	if options.Draft != nil {
		body["draft"] = *options.Draft
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var mergeRequest GitLabMergeRequest
	if err := json.NewDecoder(resp.Body).Decode(&mergeRequest); err != nil {
		return nil, fmt.Errorf("failed to decode merge request response: %w", err)
	}

	return &mergeRequest, nil
}

// CreateOrUpdateFile creates or updates a file in a GitLab project
func (c *GitLabClient) CreateOrUpdateFile(ctx context.Context, params CreateOrUpdateFileParams) (*GitLabCreateUpdateFileResponse, error) {
	encodedPath := url.PathEscape(params.FilePath)
	endpoint := fmt.Sprintf("/projects/%s/repository/files/%s", url.PathEscape(params.ProjectID), encodedPath)

	body := map[string]interface{}{
		"branch":         params.Branch,
		"content":        params.Content,
		"commit_message": params.CommitMessage,
	}

	if params.PreviousPath != nil {
		body["previous_path"] = *params.PreviousPath
	}

	// Check if file exists to determine method
	method := "POST"
	_, err := c.GetFileContents(ctx, params.ProjectID, params.FilePath, &params.Branch)
	if err == nil {
		method = "PUT"
	}

	resp, err := c.makeRequest(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GitLabCreateUpdateFileResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode file response: %w", err)
	}

	return &result, nil
}

// CreateCommit creates a commit with multiple file changes
func (c *GitLabClient) CreateCommit(ctx context.Context, projectID, message, branch string, actions []FileOperation) (*GitLabCommit, error) {
	endpoint := fmt.Sprintf("/projects/%s/repository/commits", url.PathEscape(projectID))

	commitActions := make([]map[string]interface{}, len(actions))
	for i, action := range actions {
		commitActions[i] = map[string]interface{}{
			"action":    "create",
			"file_path": action.Path,
			"content":   action.Content,
		}
	}

	body := map[string]interface{}{
		"branch":         branch,
		"commit_message": message,
		"actions":        commitActions,
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var commit GitLabCommit
	if err := json.NewDecoder(resp.Body).Decode(&commit); err != nil {
		return nil, fmt.Errorf("failed to decode commit response: %w", err)
	}

	return &commit, nil
}

// SearchProjects searches for GitLab projects
func (c *GitLabClient) SearchProjects(ctx context.Context, query string, page, perPage int) (*GitLabSearchResponse, error) {
	endpoint := "/projects"

	params := url.Values{}
	params.Set("search", query)
	params.Set("page", strconv.Itoa(page))
	params.Set("per_page", strconv.Itoa(perPage))

	endpoint += "?" + params.Encode()

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var projects []GitLabRepository
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	// Get total count from headers
	totalStr := resp.Header.Get("X-Total")
	count := 0
	if totalStr != "" {
		count, _ = strconv.Atoi(totalStr)
	}

	return &GitLabSearchResponse{
		Count: count,
		Items: projects,
	}, nil
}

// CreateRepository creates a new GitLab project
func (c *GitLabClient) CreateRepository(ctx context.Context, options CreateRepositoryOptions) (*GitLabRepository, error) {
	endpoint := "/projects"

	body := map[string]interface{}{
		"name": options.Name,
	}

	if options.Description != nil {
		body["description"] = *options.Description
	}
	if options.Visibility != nil {
		body["visibility"] = *options.Visibility
	}
	if options.InitializeWithReadme != nil {
		body["initialize_with_readme"] = *options.InitializeWithReadme
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var repository GitLabRepository
	if err := json.NewDecoder(resp.Body).Decode(&repository); err != nil {
		return nil, fmt.Errorf("failed to decode repository response: %w", err)
	}

	return &repository, nil
}

func main() {
	// Get environment variables
	accessToken := os.Getenv("GITLAB_PERSONAL_ACCESS_TOKEN")
	if accessToken == "" {
		log.Fatal("GITLAB_PERSONAL_ACCESS_TOKEN environment variable is not set")
	}

	apiURL := os.Getenv("GITLAB_API_URL")

	// Create GitLab client
	client := NewGitLabClient(apiURL, accessToken)

	// Create MCP server
	server := NewMCPServer(client)

	// Run the server
	if err := server.Run(); err != nil {
		log.Fatal("Failed to run MCP server:", err)
	}
}
