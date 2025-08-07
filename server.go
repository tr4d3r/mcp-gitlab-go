package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

// MCPServer represents the Model Context Protocol server
type MCPServer struct {
	gitlabClient *GitLabClient
}

// NewMCPServer creates a new MCP server instance
func NewMCPServer(client *GitLabClient) *MCPServer {
	return &MCPServer{
		gitlabClient: client,
	}
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// ToolRequest represents an incoming tool request
type ToolRequest struct {
	Method string `json:"method"`
	Params struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	} `json:"params"`
}

// ToolResponse represents a tool response
type ToolResponse struct {
	Content []Content `json:"content"`
}

// Content represents response content
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ListToolsResponse represents the response to list_tools
type ListToolsResponse struct {
	Tools []Tool `json:"tools"`
}

// createJSONSchema creates a basic JSON schema for the given type
func createJSONSchema(schemaType string, properties map[string]interface{}, required []string) map[string]interface{} {
	schema := map[string]interface{}{
		"type":       schemaType,
		"properties": properties,
	}
	
	if len(required) > 0 {
		schema["required"] = required
	}
	
	return schema
}

// getToolSchemas returns the input schemas for all tools
func (s *MCPServer) getToolSchemas() map[string]interface{} {
	schemas := make(map[string]interface{})
	
	// create_or_update_file schema
	schemas["create_or_update_file"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"file_path": map[string]interface{}{
			"type":        "string",
			"description": "Path where to create/update the file",
		},
		"content": map[string]interface{}{
			"type":        "string",
			"description": "Content of the file",
		},
		"commit_message": map[string]interface{}{
			"type":        "string",
			"description": "Commit message",
		},
		"branch": map[string]interface{}{
			"type":        "string",
			"description": "Branch to create/update the file in",
		},
		"previous_path": map[string]interface{}{
			"type":        "string",
			"description": "Path of the file to move/rename",
		},
	}, []string{"project_id", "file_path", "content", "commit_message", "branch"})
	
	// search_repositories schema
	schemas["search_repositories"] = createJSONSchema("object", map[string]interface{}{
		"search": map[string]interface{}{
			"type":        "string",
			"description": "Search query",
		},
		"page": map[string]interface{}{
			"type":        "number",
			"description": "Page number for pagination (default: 1)",
		},
		"per_page": map[string]interface{}{
			"type":        "number",
			"description": "Number of results per page (default: 20)",
		},
	}, []string{"search"})
	
	// create_repository schema
	schemas["create_repository"] = createJSONSchema("object", map[string]interface{}{
		"name": map[string]interface{}{
			"type":        "string",
			"description": "Repository name",
		},
		"description": map[string]interface{}{
			"type":        "string",
			"description": "Repository description",
		},
		"visibility": map[string]interface{}{
			"type":        "string",
			"enum":        []string{"private", "internal", "public"},
			"description": "Repository visibility level",
		},
		"initialize_with_readme": map[string]interface{}{
			"type":        "boolean",
			"description": "Initialize with README.md",
		},
	}, []string{"name"})
	
	// get_file_contents schema
	schemas["get_file_contents"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"file_path": map[string]interface{}{
			"type":        "string",
			"description": "Path to the file or directory",
		},
		"ref": map[string]interface{}{
			"type":        "string",
			"description": "Branch/tag/commit to get contents from",
		},
	}, []string{"project_id", "file_path"})
	
	// push_files schema
	schemas["push_files"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"branch": map[string]interface{}{
			"type":        "string",
			"description": "Branch to push to",
		},
		"files": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"file_path": map[string]interface{}{
						"type":        "string",
						"description": "Path where to create the file",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "Content of the file",
					},
				},
				"required": []string{"file_path", "content"},
			},
			"description": "Array of files to push",
		},
		"commit_message": map[string]interface{}{
			"type":        "string",
			"description": "Commit message",
		},
	}, []string{"project_id", "branch", "files", "commit_message"})
	
	// create_issue schema
	schemas["create_issue"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"title": map[string]interface{}{
			"type":        "string",
			"description": "Issue title",
		},
		"description": map[string]interface{}{
			"type":        "string",
			"description": "Issue description",
		},
		"assignee_ids": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "number",
			},
			"description": "Array of user IDs to assign",
		},
		"labels": map[string]interface{}{
			"type": "array",
			"items": map[string]interface{}{
				"type": "string",
			},
			"description": "Array of label names",
		},
		"milestone_id": map[string]interface{}{
			"type":        "number",
			"description": "Milestone ID to assign",
		},
	}, []string{"project_id", "title"})
	
	// create_merge_request schema
	schemas["create_merge_request"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"title": map[string]interface{}{
			"type":        "string",
			"description": "Merge request title",
		},
		"description": map[string]interface{}{
			"type":        "string",
			"description": "Merge request description",
		},
		"source_branch": map[string]interface{}{
			"type":        "string",
			"description": "Branch containing changes",
		},
		"target_branch": map[string]interface{}{
			"type":        "string",
			"description": "Branch to merge into",
		},
		"draft": map[string]interface{}{
			"type":        "boolean",
			"description": "Create as draft merge request",
		},
		"allow_collaboration": map[string]interface{}{
			"type":        "boolean",
			"description": "Allow commits from upstream members",
		},
	}, []string{"project_id", "title", "source_branch", "target_branch"})
	
	// fork_repository schema
	schemas["fork_repository"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"namespace": map[string]interface{}{
			"type":        "string",
			"description": "Namespace to fork to (full path)",
		},
	}, []string{"project_id"})
	
	// create_branch schema
	schemas["create_branch"] = createJSONSchema("object", map[string]interface{}{
		"project_id": map[string]interface{}{
			"type":        "string",
			"description": "Project ID or URL-encoded path",
		},
		"branch": map[string]interface{}{
			"type":        "string",
			"description": "Name for the new branch",
		},
		"ref": map[string]interface{}{
			"type":        "string",
			"description": "Source branch/commit for new branch",
		},
	}, []string{"project_id", "branch"})
	
	return schemas
}

// listTools handles the list_tools request
func (s *MCPServer) listTools() ListToolsResponse {
	schemas := s.getToolSchemas()
	
	tools := []Tool{
		{
			Name:        "create_or_update_file",
			Description: "Create or update a single file in a GitLab project",
			InputSchema: schemas["create_or_update_file"],
		},
		{
			Name:        "search_repositories",
			Description: "Search for GitLab projects",
			InputSchema: schemas["search_repositories"],
		},
		{
			Name:        "create_repository",
			Description: "Create a new GitLab project",
			InputSchema: schemas["create_repository"],
		},
		{
			Name:        "get_file_contents",
			Description: "Get the contents of a file or directory from a GitLab project",
			InputSchema: schemas["get_file_contents"],
		},
		{
			Name:        "push_files",
			Description: "Push multiple files to a GitLab project in a single commit",
			InputSchema: schemas["push_files"],
		},
		{
			Name:        "create_issue",
			Description: "Create a new issue in a GitLab project",
			InputSchema: schemas["create_issue"],
		},
		{
			Name:        "create_merge_request",
			Description: "Create a new merge request in a GitLab project",
			InputSchema: schemas["create_merge_request"],
		},
		{
			Name:        "fork_repository",
			Description: "Fork a GitLab project to your account or specified namespace",
			InputSchema: schemas["fork_repository"],
		},
		{
			Name:        "create_branch",
			Description: "Create a new branch in a GitLab project",
			InputSchema: schemas["create_branch"],
		},
	}
	
	return ListToolsResponse{Tools: tools}
}

// parseArguments parses arguments from interface{} to specific types
func parseArguments(args map[string]interface{}, target interface{}) error {
	jsonData, err := json.Marshal(args)
	if err != nil {
		return fmt.Errorf("failed to marshal arguments: %w", err)
	}
	
	if err := json.Unmarshal(jsonData, target); err != nil {
		return fmt.Errorf("failed to unmarshal arguments: %w", err)
	}
	
	return nil
}

// callTool handles tool execution requests
func (s *MCPServer) callTool(ctx context.Context, request ToolRequest) (ToolResponse, error) {
	switch request.Params.Name {
	case "fork_repository":
		var params ForkRepositoryParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		fork, err := s.gitlabClient.ForkProject(ctx, params.ProjectID, params.Namespace)
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(fork, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "create_branch":
		var params CreateBranchParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		ref := "HEAD"
		if params.Ref != nil {
			ref = *params.Ref
		}
		
		branch, err := s.gitlabClient.CreateBranch(ctx, params.ProjectID, CreateBranchOptions{
			Name: params.Branch,
			Ref:  ref,
		})
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(branch, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "search_repositories":
		var params SearchRepositoriesParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		page := 1
		if params.Page != nil {
			page = *params.Page
		}
		
		perPage := 20
		if params.PerPage != nil {
			perPage = *params.PerPage
		}
		
		results, err := s.gitlabClient.SearchProjects(ctx, params.Search, page, perPage)
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(results, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "create_repository":
		var params CreateRepositoryParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		repository, err := s.gitlabClient.CreateRepository(ctx, CreateRepositoryOptions{
			Name:                 params.Name,
			Description:          params.Description,
			Visibility:           params.Visibility,
			InitializeWithReadme: params.InitializeWithReadme,
		})
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(repository, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "get_file_contents":
		var params GetFileContentsParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		contents, err := s.gitlabClient.GetFileContents(ctx, params.ProjectID, params.FilePath, params.Ref)
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(contents, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "create_or_update_file":
		var params CreateOrUpdateFileParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		result, err := s.gitlabClient.CreateOrUpdateFile(ctx, params)
		if err != nil {
			return ToolResponse{}, err
		}
		
		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(resultJSON)}}}, nil
		
	case "push_files":
		var params PushFilesParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		actions := make([]FileOperation, len(params.Files))
		for i, file := range params.Files {
			actions[i] = FileOperation{
				Path:    file.FilePath,
				Content: file.Content,
			}
		}
		
		result, err := s.gitlabClient.CreateCommit(ctx, params.ProjectID, params.CommitMessage, params.Branch, actions)
		if err != nil {
			return ToolResponse{}, err
		}
		
		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(resultJSON)}}}, nil
		
	case "create_issue":
		var params CreateIssueParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		issue, err := s.gitlabClient.CreateIssue(ctx, params.ProjectID, CreateIssueOptions{
			Title:       params.Title,
			Description: params.Description,
			AssigneeIDs: params.AssigneeIDs,
			MilestoneID: params.MilestoneID,
			Labels:      params.Labels,
		})
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(issue, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	case "create_merge_request":
		var params CreateMergeRequestParams
		if err := parseArguments(request.Params.Arguments, &params); err != nil {
			return ToolResponse{}, err
		}
		
		mergeRequest, err := s.gitlabClient.CreateMergeRequest(ctx, params.ProjectID, CreateMergeRequestOptions{
			Title:              params.Title,
			Description:        params.Description,
			SourceBranch:       params.SourceBranch,
			TargetBranch:       params.TargetBranch,
			AllowCollaboration: params.AllowCollaboration,
			Draft:              params.Draft,
		})
		if err != nil {
			return ToolResponse{}, err
		}
		
		result, _ := json.MarshalIndent(mergeRequest, "", "  ")
		return ToolResponse{Content: []Content{{Type: "text", Text: string(result)}}}, nil
		
	default:
		return ToolResponse{}, fmt.Errorf("unknown tool: %s", request.Params.Name)
	}
}

// Run starts the MCP server and handles requests via stdio
func (s *MCPServer) Run() error {
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	
	log.Println("GitLab MCP Server running on stdio")
	
	for {
		var request map[string]interface{}
		if err := decoder.Decode(&request); err != nil {
			if err == io.EOF {
				break
			}
			log.Printf("Failed to decode request: %v", err)
			continue
		}
		
		method, ok := request["method"].(string)
		if !ok {
			log.Println("Request missing method field")
			continue
		}
		
		ctx := context.Background()
		
		switch method {
		case "tools/list":
			response := s.listTools()
			if err := encoder.Encode(map[string]interface{}{
				"id":     request["id"],
				"result": response,
			}); err != nil {
				log.Printf("Failed to encode list tools response: %v", err)
			}
			
		case "tools/call":
			var toolRequest ToolRequest
			requestBytes, _ := json.Marshal(request)
			if err := json.Unmarshal(requestBytes, &toolRequest); err != nil {
				log.Printf("Failed to parse tool request: %v", err)
				continue
			}
			
			response, err := s.callTool(ctx, toolRequest)
			if err != nil {
				if err := encoder.Encode(map[string]interface{}{
					"id": request["id"],
					"error": map[string]interface{}{
						"code":    -1,
						"message": err.Error(),
					},
				}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				continue
			}
			
			if err := encoder.Encode(map[string]interface{}{
				"id":     request["id"],
				"result": response,
			}); err != nil {
				log.Printf("Failed to encode tool response: %v", err)
			}
			
		default:
			log.Printf("Unknown method: %s", method)
		}
	}
	
	return nil
}
