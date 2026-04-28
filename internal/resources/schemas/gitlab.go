package schemas

import "github.com/jackc/pgx/v5/pgtype"

type ConnectGitLabBody struct {
	AccessToken string `json:"accessToken" validate:"required"`
}

type GitLabProjectResponse struct {
	ID                int32  `json:"id"`
	Name              string `json:"name"`
	PathWithNamespace string `json:"pathWithNamespace"`
	WebURL            string `json:"webUrl"`
	HTTPURLToRepo     string `json:"httpUrlToRepo"`
}

type MRAuthor struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

type MergeRequestResponse struct {
	IID          int32      `json:"iid"`
	ProjectID    int32      `json:"projectId"`
	Title        string     `json:"title"`
	State        string     `json:"state"`
	Draft        bool       `json:"draft"`
	WebURL       string     `json:"webUrl"`
	SourceBranch string     `json:"sourceBranch"`
	TargetBranch string     `json:"targetBranch"`
	Author       MRAuthor   `json:"author"`
	Assignees    []MRAuthor `json:"assignees"`
	Labels       []string   `json:"labels"`
	Milestone    string     `json:"milestone"`
	CreatedAt    string     `json:"createdAt"`
	UpdatedAt    string     `json:"updatedAt"`
	MergedAt     string     `json:"mergedAt"`
	PrID         string     `json:"prId"`
}

type MergeRequestDiffFileResponse struct {
	OldPath       string `json:"oldPath"`
	NewPath       string `json:"newPath"`
	NewFile       bool   `json:"newFile"`
	RenamedFile   bool   `json:"renamedFile"`
	DeletedFile   bool   `json:"deletedFile"`
	GeneratedFile bool   `json:"generatedFile"`
	Collapsed     bool   `json:"collapsed"`
	TooLarge      bool   `json:"tooLarge"`
	Diff          string `json:"diff"`
}

type MergeRequestDiffResponse struct {
	Files   []MergeRequestDiffFileResponse `json:"files"`
	RawDiff string                         `json:"rawDiff"`
}

type PullRequestInfoResponse struct {
	ID               pgtype.UUID        `json:"id"`
	ExternalPrNumber int32              `json:"externalPrNumber"`
	Name             string             `json:"name"`
	Description      string             `json:"description"`
	State            string             `json:"state"`
	SourceBranch     string             `json:"sourceBranch"`
	TargetBranch     string             `json:"targetBranch"`
	CreatedAt        pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt        pgtype.Timestamptz `json:"updatedAt"`
	Author           MRAuthor           `json:"author"`
	Repository       struct {
		ID   pgtype.UUID `json:"id"`
		Name string      `json:"name"`
	} `json:"repository"`
	Project *ProjectResponse `json:"project"`
	Task    *TaskResponse    `json:"task"`
	Sprint  *struct {
		ID   pgtype.UUID `json:"id"`
		Name string      `json:"name"`
	} `json:"sprint"`
}

type MergeRequestCommitResponse struct {
	ID               string              `json:"id"`
	ShortID          string              `json:"shortId"`
	CreatedAt        string              `json:"createdAt"`
	ParentIDs        []string            `json:"parentIds"`
	Title            string              `json:"title"`
	Message          string              `json:"message"`
	AuthorName       string              `json:"authorName"`
	AuthorEmail      string              `json:"authorEmail"`
	AuthoredDate     string              `json:"authoredDate"`
	CommitterName    string              `json:"committerName"`
	CommitterEmail   string              `json:"committerEmail"`
	CommittedDate    string              `json:"committedDate"`
	Trailers         map[string]string   `json:"trailers"`
	ExtendedTrailers map[string][]string `json:"extendedTrailers"`
	WebURL           string              `json:"webUrl"`
}

type ListMergeRequestsQuery struct {
	State           string `query:"state"           validate:"omitempty,oneof=opened closed merged locked all"`
	IIDs            string `query:"iids"`
	Milestone       string `query:"milestone"`
	Labels          string `query:"labels"`
	MyReactionEmoji string `query:"myReactionEmoji"`
}

type EditMergeRequestBody struct {
	Title       string `json:"title"       validate:"omitempty"`
	Description string `json:"description" validate:"omitempty"`
}

type GetMRPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId"    validate:"required,uuid"`
	MrID      string `path:"mrId"      validate:"required,uuid"`
}

type FinishMergeRequestBody struct {
	Action string `json:"action" validate:"required,oneof=close merge"`
}

type GitlabEventReqHeaders struct {
	Secret string `header:"X-GitLab-Secret" validate:"required"`
	Host   string `header:"X-GitLab-Host" validate:"required"`
}

type PushEventReqBody struct {
	ObjectKind        string         `json:"object_kind" validate:"required"`
	EventName         string         `json:"event_name" validate:"required"`
	Before            string         `json:"before" validate:"required"`
	After             string         `json:"after" validate:"required"`
	Ref               string         `json:"ref" validate:"required"`
	RefProtected      bool           `json:"ref_protected"`
	CheckoutSha       string         `json:"checkout_sha"`
	Message           string         `json:"message"`
	UserID            int            `json:"user_id"`
	UserName          string         `json:"user_name"`
	UserUsername      string         `json:"user_username"`
	UserEmail         string         `json:"user_email"`
	UserAvatar        string         `json:"user_avatar"`
	ProjectID         int            `json:"project_id"`
	TotalCommitsCount int            `json:"total_commits_count"`
	PushOptions       map[string]any `json:"push_options"`
	Project           struct {
		ID                int     `json:"id"`
		Name              string  `json:"name"`
		Description       string  `json:"description"`
		WebURL            string  `json:"web_url"`
		AvatarURL         *string `json:"avatar_url"`
		GitSSHURL         string  `json:"git_ssh_url"`
		GitHTTPURL        string  `json:"git_http_url"`
		Namespace         string  `json:"namespace"`
		VisibilityLevel   int     `json:"visibility_level"`
		PathWithNamespace string  `json:"path_with_namespace"`
		DefaultBranch     string  `json:"default_branch"`
		CIConfigPath      *string `json:"ci_config_path"`
		Homepage          string  `json:"homepage"`
		URL               string  `json:"url"`
		SSHURL            string  `json:"ssh_url"`
		HTTPURL           string  `json:"http_url"`
	} `json:"project"`
	Commits []struct {
		ID        string `json:"id"`
		Message   string `json:"message"`
		Title     string `json:"title"`
		Timestamp string `json:"timestamp"`
		URL       string `json:"url"`
		Author    struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
		Added    []string `json:"added"`
		Modified []string `json:"modified"`
		Removed  []string `json:"removed"`
	} `json:"commits"`
	Repository struct {
		Name            string `json:"name"`
		URL             string `json:"url"`
		Description     string `json:"description"`
		Homepage        string `json:"homepage"`
		GitHTTPURL      string `json:"git_http_url"`
		GitSSHURL       string `json:"git_ssh_url"`
		VisibilityLevel int    `json:"visibility_level"`
	} `json:"repository"`
}

type MergeRequestEventReqBody struct {
	ObjectKind string `json:"object_kind" validate:"required"`
	EventType  string `json:"event_type" validate:"required"`
	User       struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		AvatarURL string `json:"avatar_url"`
		Email     string `json:"email"`
	} `json:"user"`
	Project struct {
		ID                int     `json:"id"`
		Name              string  `json:"name"`
		Description       string  `json:"description"`
		WebURL            string  `json:"web_url"`
		AvatarURL         *string `json:"avatar_url"`
		GitSSHURL         string  `json:"git_ssh_url"`
		GitHTTPURL        string  `json:"git_http_url"`
		Namespace         string  `json:"namespace"`
		VisibilityLevel   int     `json:"visibility_level"`
		PathWithNamespace string  `json:"path_with_namespace"`
		DefaultBranch     string  `json:"default_branch"`
		CIConfigPath      *string `json:"ci_config_path"`
	} `json:"project"`
	ObjectAttributes struct {
		AuthorID                    int            `json:"author_id"`
		CreatedAt                   string         `json:"created_at"`
		Description                 string         `json:"description"`
		Draft                       bool           `json:"draft"`
		HeadPipelineID              *int           `json:"head_pipeline_id"`
		ID                          int            `json:"id"`
		IID                         int            `json:"iid"`
		LastEditedAt                *string        `json:"last_edited_at"`
		LastEditedByID              *int           `json:"last_edited_by_id"`
		MergeCommitSha              *string        `json:"merge_commit_sha"`
		MergeError                  *string        `json:"merge_error"`
		MergeParams                 map[string]any `json:"merge_params"`
		MergeStatus                 string         `json:"merge_status"`
		MergeUserID                 *int           `json:"merge_user_id"`
		MergeWhenPipelineSucceeds   bool           `json:"merge_when_pipeline_succeeds"`
		MilestoneID                 *int           `json:"milestone_id"`
		SourceBranch                string         `json:"source_branch"`
		SourceProjectID             int            `json:"source_project_id"`
		StateID                     int            `json:"state_id"`
		TargetBranch                string         `json:"target_branch"`
		TargetProjectID             int            `json:"target_project_id"`
		TimeEstimate                int            `json:"time_estimate"`
		Title                       string         `json:"title"`
		UpdatedAt                   string         `json:"updated_at"`
		UpdatedByID                 *int           `json:"updated_by_id"`
		PreparedAt                  *string        `json:"prepared_at"`
		AssigneeIDs                 []int          `json:"assignee_ids"`
		BlockingDiscussionsResolved bool           `json:"blocking_discussions_resolved"`
		DetailedMergeStatus         string         `json:"detailed_merge_status"`
		FirstContribution           bool           `json:"first_contribution"`
		State                       string         `json:"state"`
		System                      bool           `json:"system"`
		URL                         string         `json:"url"`
		Action                      string         `json:"action"`
		ReviewerIDs                 []int          `json:"reviewer_ids"`
		Labels                      []struct {
			ID          int     `json:"id"`
			Title       string  `json:"title"`
			Color       string  `json:"color"`
			ProjectID   *int    `json:"project_id"`
			CreatedAt   string  `json:"created_at"`
			UpdatedAt   string  `json:"updated_at"`
			Template    bool    `json:"template"`
			Description *string `json:"description"`
			Type        string  `json:"type"`
			GroupID     *int    `json:"group_id"`
		} `json:"labels"`
		LastCommit struct {
			ID        string `json:"id"`
			Message   string `json:"message"`
			Title     string `json:"title"`
			Timestamp string `json:"timestamp"`
			URL       string `json:"url"`
			Author    struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			} `json:"author"`
		} `json:"last_commit"`
		Source struct {
			ID                int     `json:"id"`
			Name              string  `json:"name"`
			Description       string  `json:"description"`
			WebURL            string  `json:"web_url"`
			AvatarURL         *string `json:"avatar_url"`
			GitSSHURL         string  `json:"git_ssh_url"`
			GitHTTPURL        string  `json:"git_http_url"`
			Namespace         string  `json:"namespace"`
			VisibilityLevel   int     `json:"visibility_level"`
			PathWithNamespace string  `json:"path_with_namespace"`
			DefaultBranch     string  `json:"default_branch"`
			CIConfigPath      *string `json:"ci_config_path"`
		} `json:"source"`
		Target struct {
			ID                int     `json:"id"`
			Name              string  `json:"name"`
			Description       string  `json:"description"`
			WebURL            string  `json:"web_url"`
			AvatarURL         *string `json:"avatar_url"`
			GitSSHURL         string  `json:"git_ssh_url"`
			GitHTTPURL        string  `json:"git_http_url"`
			Namespace         string  `json:"namespace"`
			VisibilityLevel   int     `json:"visibility_level"`
			PathWithNamespace string  `json:"path_with_namespace"`
			DefaultBranch     string  `json:"default_branch"`
			CIConfigPath      *string `json:"ci_config_path"`
		} `json:"target"`
	} `json:"object_attributes"`
	Changes struct {
		MergeStatus struct {
			Previous string `json:"previous"`
			Current  string `json:"current"`
		} `json:"merge_status"`
		UpdatedAt struct {
			Previous string `json:"previous"`
			Current  string `json:"current"`
		} `json:"updated_at"`
		PreparedAt struct {
			Previous *string `json:"previous"`
			Current  *string `json:"current"`
		} `json:"prepared_at"`
	} `json:"changes"`
	Assignees []struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		AvatarURL string `json:"avatar_url"`
		Email     string `json:"email"`
	} `json:"assignees"`
	Reviewers []struct {
		ID          int    `json:"id"`
		Name        string `json:"name"`
		Username    string `json:"username"`
		AvatarURL   string `json:"avatar_url"`
		Email       string `json:"email"`
		State       string `json:"state"`
		ReRequested bool   `json:"re_requested"`
	} `json:"reviewers"`
}
