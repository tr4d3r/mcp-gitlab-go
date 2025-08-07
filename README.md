# GitLab MCP Server (Go)

A Go implementation of the Model Context Protocol (MCP) server for interacting with the GitLab API.

## Features

- Create and update files in GitLab repositories
- Search for GitLab projects
- Create new GitLab projects
- Get file contents from repositories
- Push multiple files in a single commit
- Create issues
- Create merge requests
- Fork repositories
- Create branches

## Prerequisites

- Go 1.21 or later
- GitLab Personal Access Token

## Installation

1. Clone this repository
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Build the binary:
   ```bash
   go build -o mcp-server-gitlab
   ```

## Configuration

Set the following environment variables:

- `GITLAB_PERSONAL_ACCESS_TOKEN`: Your GitLab personal access token (required)
- `GITLAB_API_URL`: GitLab API URL (optional, defaults to `https://gitlab.com/api/v4`)

## Usage

The server communicates via stdio using the Model Context Protocol:

```bash
export GITLAB_PERSONAL_ACCESS_TOKEN="your-token-here"
./mcp-server-gitlab
```

## Available Tools

### create_or_update_file
Create or update a single file in a GitLab project.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `file_path` (string): Path where to create/update the file
- `content` (string): Content of the file
- `commit_message` (string): Commit message
- `branch` (string): Branch to create/update the file in
- `previous_path` (string, optional): Path of the file to move/rename

### search_repositories
Search for GitLab projects.

**Parameters:**
- `search` (string): Search query
- `page` (number, optional): Page number for pagination (default: 1)
- `per_page` (number, optional): Number of results per page (default: 20)

### create_repository
Create a new GitLab project.

**Parameters:**
- `name` (string): Repository name
- `description` (string, optional): Repository description
- `visibility` (string, optional): Repository visibility level (private, internal, public)
- `initialize_with_readme` (boolean, optional): Initialize with README.md

### get_file_contents
Get the contents of a file or directory from a GitLab project.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `file_path` (string): Path to the file or directory
- `ref` (string, optional): Branch/tag/commit to get contents from

### push_files
Push multiple files to a GitLab project in a single commit.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `branch` (string): Branch to push to
- `files` (array): Array of files to push
  - `file_path` (string): Path where to create the file
  - `content` (string): Content of the file
- `commit_message` (string): Commit message

### create_issue
Create a new issue in a GitLab project.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `title` (string): Issue title
- `description` (string, optional): Issue description
- `assignee_ids` (array, optional): Array of user IDs to assign
- `labels` (array, optional): Array of label names
- `milestone_id` (number, optional): Milestone ID to assign

### create_merge_request
Create a new merge request in a GitLab project.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `title` (string): Merge request title
- `description` (string, optional): Merge request description
- `source_branch` (string): Branch containing changes
- `target_branch` (string): Branch to merge into
- `draft` (boolean, optional): Create as draft merge request
- `allow_collaboration` (boolean, optional): Allow commits from upstream members

### fork_repository
Fork a GitLab project to your account or specified namespace.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `namespace` (string, optional): Namespace to fork to (full path)

### create_branch
Create a new branch in a GitLab project.

**Parameters:**
- `project_id` (string): Project ID or URL-encoded path
- `branch` (string): Name for the new branch
- `ref` (string, optional): Source branch/commit for new branch

## Development

### Building

```bash
go build -o mcp-server-gitlab
```

### Testing

```bash
go test ./...
```

### Linting

```bash
golangci-lint run
```

## License

MIT License - see the original TypeScript project for license details.

