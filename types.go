package main

import "time"

// Base types for common fields
type GitLabAuthor struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Date  string `json:"date"`
}

// Repository related types
type GitLabOwner struct {
	Username  string `json:"username"`
	ID        int    `json:"id"`
	AvatarURL string `json:"avatar_url"`
	WebURL    string `json:"web_url"`
	Name      string `json:"name"`
	State     string `json:"state"`
}

type GitLabRepository struct {
	ID                  int          `json:"id"`
	Name                string       `json:"name"`
	PathWithNamespace   string       `json:"path_with_namespace"`
	Visibility          string       `json:"visibility"`
	Owner               *GitLabOwner `json:"owner,omitempty"`
	WebURL              string       `json:"web_url"`
	Description         *string      `json:"description"`
	Fork                *bool        `json:"fork,omitempty"`
	SSHURLToRepo        string       `json:"ssh_url_to_repo"`
	HTTPURLToRepo       string       `json:"http_url_to_repo"`
	CreatedAt           string       `json:"created_at"`
	LastActivityAt      string       `json:"last_activity_at"`
	DefaultBranch       string       `json:"default_branch"`
}

// File content types
type GitLabFileContent struct {
	FileName       string `json:"file_name"`
	FilePath       string `json:"file_path"`
	Size           int    `json:"size"`
	Encoding       string `json:"encoding"`
	Content        string `json:"content"`
	ContentSHA256  string `json:"content_sha256"`
	Ref            string `json:"ref"`
	BlobID         string `json:"blob_id"`
	LastCommitID   string `json:"last_commit_id"`
}

type GitLabDirectoryContent struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Type   string `json:"type"`
	Mode   string `json:"mode"`
	ID     string `json:"id"`
	WebURL string `json:"web_url"`
}

type GitLabContent struct {
	FileContent      *GitLabFileContent        `json:"file_content,omitempty"`
	DirectoryContent []GitLabDirectoryContent `json:"directory_content,omitempty"`
}

// Operation types
type FileOperation struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Tree and commit types
type GitLabTreeEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"` // "blob" or "tree"
	Path string `json:"path"`
	Mode string `json:"mode"`
}

type GitLabTree struct {
	ID   string            `json:"id"`
	Tree []GitLabTreeEntry `json:"tree"`
}

type GitLabCommit struct {
	ID              string   `json:"id"`
	ShortID         string   `json:"short_id"`
	Title           string   `json:"title"`
	AuthorName      string   `json:"author_name"`
	AuthorEmail     string   `json:"author_email"`
	AuthoredDate    string   `json:"authored_date"`
	CommitterName   string   `json:"committer_name"`
	CommitterEmail  string   `json:"committer_email"`
	CommittedDate   string   `json:"committed_date"`
	WebURL          string   `json:"web_url"`
	ParentIDs       []string `json:"parent_ids"`
}

// Reference type
type GitLabReference struct {
	Name   string `json:"name"`
	Commit struct {
		ID     string `json:"id"`
		WebURL string `json:"web_url"`
	} `json:"commit"`
}

// Input types for operations
type CreateRepositoryOptions struct {
	Name                  string  `json:"name"`
	Description           *string `json:"description,omitempty"`
	Visibility            *string `json:"visibility,omitempty"` // "private", "internal", "public"
	InitializeWithReadme  *bool   `json:"initialize_with_readme,omitempty"`
}

type CreateIssueOptions struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	AssigneeIDs []int   `json:"assignee_ids,omitempty"`
	MilestoneID *int    `json:"milestone_id,omitempty"`
	Labels      []string `json:"labels,omitempty"`
}

type CreateMergeRequestOptions struct {
	Title              string  `json:"title"`
	Description        *string `json:"description,omitempty"`
	SourceBranch       string  `json:"source_branch"`
	TargetBranch       string  `json:"target_branch"`
	AllowCollaboration *bool   `json:"allow_collaboration,omitempty"`
	Draft              *bool   `json:"draft,omitempty"`
}

type CreateBranchOptions struct {
	Name string `json:"name"`
	Ref  string `json:"ref"`
}

// Response types for operations
type GitLabCreateUpdateFileResponse struct {
	FilePath  string              `json:"file_path"`
	Branch    string              `json:"branch"`
	CommitID  string              `json:"commit_id"`
	Content   *GitLabFileContent `json:"content,omitempty"`
}

type GitLabSearchResponse struct {
	Count int                `json:"count"`
	Items []GitLabRepository `json:"items"`
}

// Fork related types
type GitLabForkParent struct {
	Name              string `json:"name"`
	PathWithNamespace string `json:"path_with_namespace"`
	Owner             struct {
		Username  string `json:"username"`
		ID        int    `json:"id"`
		AvatarURL string `json:"avatar_url"`
	} `json:"owner"`
	WebURL string `json:"web_url"`
}

type GitLabFork struct {
	GitLabRepository
	ForkedFromProject *GitLabForkParent `json:"forked_from_project,omitempty"`
}

// Issue related types
type GitLabLabel struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Color       string  `json:"color"`
	Description *string `json:"description,omitempty"`
}

type GitLabUser struct {
	Username  string `json:"username"`
	ID        int    `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	WebURL    string `json:"web_url"`
}

type GitLabMilestone struct {
	ID          int    `json:"id"`
	IID         int    `json:"iid"`
	Title       string `json:"title"`
	Description string `json:"description"`
	State       string `json:"state"`
	WebURL      string `json:"web_url"`
}

type GitLabIssue struct {
	ID          int               `json:"id"`
	IID         int               `json:"iid"`
	ProjectID   int               `json:"project_id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	State       string            `json:"state"`
	Author      GitLabUser        `json:"author"`
	Assignees   []GitLabUser      `json:"assignees"`
	Labels      []GitLabLabel     `json:"labels"`
	Milestone   *GitLabMilestone  `json:"milestone"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ClosedAt    *time.Time        `json:"closed_at"`
	WebURL      string            `json:"web_url"`
}

// Merge Request related types
type GitLabMergeRequestDiffRef struct {
	BaseSHA  string `json:"base_sha"`
	HeadSHA  string `json:"head_sha"`
	StartSHA string `json:"start_sha"`
}

type GitLabMergeRequest struct {
	ID              int                        `json:"id"`
	IID             int                        `json:"iid"`
	ProjectID       int                        `json:"project_id"`
	Title           string                     `json:"title"`
	Description     string                     `json:"description"`
	State           string                     `json:"state"`
	Merged          *bool                      `json:"merged,omitempty"`
	Author          GitLabUser                 `json:"author"`
	Assignees       []GitLabUser               `json:"assignees"`
	SourceBranch    string                     `json:"source_branch"`
	TargetBranch    string                     `json:"target_branch"`
	DiffRefs        *GitLabMergeRequestDiffRef `json:"diff_refs"`
	WebURL          string                     `json:"web_url"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
	MergedAt        *time.Time                 `json:"merged_at"`
	ClosedAt        *time.Time                 `json:"closed_at"`
	MergeCommitSHA  *string                    `json:"merge_commit_sha"`
}

// API Operation Parameter types
type CreateOrUpdateFileParams struct {
	ProjectID     string  `json:"project_id" validate:"required"`
	FilePath      string  `json:"file_path" validate:"required"`
	Content       string  `json:"content" validate:"required"`
	CommitMessage string  `json:"commit_message" validate:"required"`
	Branch        string  `json:"branch" validate:"required"`
	PreviousPath  *string `json:"previous_path,omitempty"`
}

type SearchRepositoriesParams struct {
	Search  string `json:"search" validate:"required"`
	Page    *int   `json:"page,omitempty"`
	PerPage *int   `json:"per_page,omitempty"`
}

type CreateRepositoryParams struct {
	Name                  string  `json:"name" validate:"required"`
	Description           *string `json:"description,omitempty"`
	Visibility            *string `json:"visibility,omitempty"`
	InitializeWithReadme  *bool   `json:"initialize_with_readme,omitempty"`
}

type GetFileContentsParams struct {
	ProjectID string  `json:"project_id" validate:"required"`
	FilePath  string  `json:"file_path" validate:"required"`
	Ref       *string `json:"ref,omitempty"`
}

type PushFilesParams struct {
	ProjectID     string `json:"project_id" validate:"required"`
	Branch        string `json:"branch" validate:"required"`
	Files         []struct {
		FilePath string `json:"file_path" validate:"required"`
		Content  string `json:"content" validate:"required"`
	} `json:"files" validate:"required"`
	CommitMessage string `json:"commit_message" validate:"required"`
}

type CreateIssueParams struct {
	ProjectID   string   `json:"project_id" validate:"required"`
	Title       string   `json:"title" validate:"required"`
	Description *string  `json:"description,omitempty"`
	AssigneeIDs []int    `json:"assignee_ids,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	MilestoneID *int     `json:"milestone_id,omitempty"`
}

type CreateMergeRequestParams struct {
	ProjectID          string  `json:"project_id" validate:"required"`
	Title              string  `json:"title" validate:"required"`
	Description        *string `json:"description,omitempty"`
	SourceBranch       string  `json:"source_branch" validate:"required"`
	TargetBranch       string  `json:"target_branch" validate:"required"`
	Draft              *bool   `json:"draft,omitempty"`
	AllowCollaboration *bool   `json:"allow_collaboration,omitempty"`
}

type ForkRepositoryParams struct {
	ProjectID string  `json:"project_id" validate:"required"`
	Namespace *string `json:"namespace,omitempty"`
}

type CreateBranchParams struct {
	ProjectID string  `json:"project_id" validate:"required"`
	Branch    string  `json:"branch" validate:"required"`
	Ref       *string `json:"ref,omitempty"`
}
