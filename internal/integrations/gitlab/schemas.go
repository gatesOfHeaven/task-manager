package gitlab

type MRListParams struct {
	State           string
	IIDs            string
	Milestone       string
	Labels          string
	MyReactionEmoji string
}

type mergeRequestListItemSchema struct {
	IID          int32  `json:"iid"`
	ProjectID    int32  `json:"project_id"`
	Title        string `json:"title"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	WebURL       string `json:"web_url"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	MergedAt     string `json:"merged_at"`
	Author       struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"author"`
	Assignees []struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"assignees"`
	Labels    []string `json:"labels"`
	Milestone *struct {
		Title string `json:"title"`
	} `json:"milestone"`
}

type keyValuePair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type MergeRequestContext struct {
	ProjectID       int32
	MergeRequestIID int32
	Title           string
	Description     string
	SourceBranch    string
	TargetBranch    string
	Overflow        bool
	Files           []MergeRequestDiffFile
	RawDiff         string
}

type MergeRequestDiffFile struct {
	OldPath       string
	NewPath       string
	NewFile       bool
	RenamedFile   bool
	DeletedFile   bool
	GeneratedFile bool
	Collapsed     bool
	TooLarge      bool
	Diff          string
}

type MergeRequestCommit struct {
	ID               string
	ShortID          string
	CreatedAt        string
	ParentIDs        []string
	Title            string
	Message          string
	AuthorName       string
	AuthorEmail      string
	AuthoredDate     string
	CommitterName    string
	CommitterEmail   string
	CommittedDate    string
	Trailers         map[string]string
	ExtendedTrailers map[string][]string
	WebURL           string
}

type MergeRequestMetadata struct {
	ProjectID       int32
	MergeRequestIID int32
	Title           string
	Description     string
	SourceBranch    string
	TargetBranch    string
	State           string
	Draft           bool
	WebURL          string
	AuthorName      string
	AuthorUsername  string
	UpdatedAt       string
	CreatedAt       string
}

type mergeRequestMetadataSchema struct {
	ID           int32  `json:"id"`
	IID          int32  `json:"iid"`
	ProjectID    int32  `json:"project_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	WebURL       string `json:"web_url"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	Author       struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	} `json:"author"`
}

type mergeRequestDiffSchema struct {
	OldPath       string `json:"old_path"`
	NewPath       string `json:"new_path"`
	NewFile       bool   `json:"new_file"`
	RenamedFile   bool   `json:"renamed_file"`
	DeletedFile   bool   `json:"deleted_file"`
	GeneratedFile bool   `json:"generated_file"`
	Collapsed     bool   `json:"collapsed"`
	TooLarge      bool   `json:"too_large"`
	Diff          string `json:"diff"`
}

type projectSchema struct {
	ID                int32    `json:"id"`
	Description       string   `json:"description"`
	DescriptionHTML   string   `json:"description_html"`
	Name              string   `json:"name"`
	NameWithNamespace string   `json:"name_with_namespace"`
	Path              string   `json:"path"`
	PathWithNamespace string   `json:"path_with_namespace"`
	CreatedAt         string   `json:"created_at"`
	DefaultBranch     string   `json:"default_branch"`
	TagList           []string `json:"tag_list"`
	Topics            []string `json:"topics"`
	SSHURLToRepo      string   `json:"ssh_url_to_repo"`
	HTTPURLToRepo     string   `json:"http_url_to_repo"`
	WebURL            string   `json:"web_url"`
	ReadmeURL         string   `json:"readme_url"`
	ForksCount        int      `json:"forks_count"`
	AvatarURL         string   `json:"avatar_url"`
	StarCount         int      `json:"star_count"`
	LastActivityAt    string   `json:"last_activity_at"`
	Visibility        string   `json:"visibility"`
	Namespace         struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Path      string `json:"path"`
		Kind      string `json:"kind"`
		FullPath  string `json:"full_path"`
		ParentID  int    `json:"parent_id"`
		AvatarURL string `json:"avatar_url"`
		WebURL    string `json:"web_url"`
	} `json:"namespace"`
	ContainerRegistryImagePrefix string `json:"container_registry_image_prefix"`
	Links                        struct {
		Self          string `json:"self"`
		Issues        string `json:"issues"`
		MergeRequests string `json:"merge_requests"`
		RepoBranches  string `json:"repo_branches"`
		Labels        string `json:"labels"`
		Events        string `json:"events"`
		Members       string `json:"members"`
		ClusterAgents string `json:"cluster_agents"`
	} `json:"_links"`
	MarkedForDeletionAt string `json:"marked_for_deletion_at"`
	MarkedForDeletionOn string `json:"marked_for_deletion_on"`
	PackagesEnabled     bool   `json:"packages_enabled"`
	EmptyRepo           bool   `json:"empty_repo"`
	Archived            bool   `json:"archived"`
	Owner               struct {
		ID          int    `json:"id"`
		Username    string `json:"username"`
		PublicEmail string `json:"public_email"`
		Name        string `json:"name"`
		State       string `json:"state"`
		Locked      bool   `json:"locked"`
		AvatarURL   string `json:"avatar_url"`
		WebURL      string `json:"web_url"`
		CreatedAt   string `json:"created_at"`
	} `json:"owner"`
	ResolveOutdatedDiffDiscussions bool `json:"resolve_outdated_diff_discussions"`
	ContainerExpirationPolicy      struct {
		Cadence         string `json:"cadence"`
		Enabled         bool   `json:"enabled"`
		KeepN           int    `json:"keep_n"`
		OlderThan       string `json:"older_than"`
		NameRegex       string `json:"name_regex"`
		NameRegexDelete string `json:"name_regex_delete"`
		NameRegexKeep   string `json:"name_regex_keep"`
		NextRunAt       string `json:"next_run_at"`
	} `json:"container_expiration_policy"`
	RepositoryObjectFormat                   string   `json:"repository_object_format"`
	IssuesEnabled                            bool     `json:"issues_enabled"`
	MergeRequestsEnabled                     bool     `json:"merge_requests_enabled"`
	WikiEnabled                              bool     `json:"wiki_enabled"`
	JobsEnabled                              bool     `json:"jobs_enabled"`
	SnippetsEnabled                          bool     `json:"snippets_enabled"`
	ContainerRegistryEnabled                 bool     `json:"container_registry_enabled"`
	ServiceDeskEnabled                       bool     `json:"service_desk_enabled"`
	ServiceDeskAddress                       string   `json:"service_desk_address"`
	CanCreateMergeRequestIn                  bool     `json:"can_create_merge_request_in"`
	IssuesAccessLevel                        string   `json:"issues_access_level"`
	RepositoryAccessLevel                    string   `json:"repository_access_level"`
	MergeRequestsAccessLevel                 string   `json:"merge_requests_access_level"`
	ForkingAccessLevel                       string   `json:"forking_access_level"`
	WikiAccessLevel                          string   `json:"wiki_access_level"`
	BuildsAccessLevel                        string   `json:"builds_access_level"`
	SnippetsAccessLevel                      string   `json:"snippets_access_level"`
	PagesAccessLevel                         string   `json:"pages_access_level"`
	AnalyticsAccessLevel                     string   `json:"analytics_access_level"`
	ContainerRegistryAccessLevel             string   `json:"container_registry_access_level"`
	SecurityAndComplianceAccessLevel         string   `json:"security_and_compliance_access_level"`
	ReleasesAccessLevel                      string   `json:"releases_access_level"`
	EnvironmentsAccessLevel                  string   `json:"environments_access_level"`
	FeatureFlagsAccessLevel                  string   `json:"feature_flags_access_level"`
	InfrastructureAccessLevel                string   `json:"infrastructure_access_level"`
	MonitorAccessLevel                       string   `json:"monitor_access_level"`
	ModelExperimentsAccessLevel              string   `json:"model_experiments_access_level"`
	ModelRegistryAccessLevel                 string   `json:"model_registry_access_level"`
	PackageRegistryAccessLevel               string   `json:"package_registry_access_level"`
	EmailsDisabled                           bool     `json:"emails_disabled"`
	EmailsEnabled                            bool     `json:"emails_enabled"`
	ShowDiffPreviewInEmail                   bool     `json:"show_diff_preview_in_email"`
	SharedRunnersEnabled                     bool     `json:"shared_runners_enabled"`
	LFSEnabled                               bool     `json:"lfs_enabled"`
	CreatorID                                int      `json:"creator_id"`
	ImportURL                                string   `json:"import_url"`
	ImportType                               string   `json:"import_type"`
	ImportStatus                             string   `json:"import_status"`
	ImportError                              string   `json:"import_error"`
	OpenIssuesCount                          int      `json:"open_issues_count"`
	UpdatedAt                                string   `json:"updated_at"`
	CIDefaultGitDepth                        int      `json:"ci_default_git_depth"`
	CIDeletePipelinesInSeconds               int      `json:"ci_delete_pipelines_in_seconds"`
	CIForwardDeploymentEnabled               bool     `json:"ci_forward_deployment_enabled"`
	CIForwardDeploymentRollbackAllowed       bool     `json:"ci_forward_deployment_rollback_allowed"`
	CIJobTokenScopeEnabled                   bool     `json:"ci_job_token_scope_enabled"`
	CISeparatedCaches                        bool     `json:"ci_separated_caches"`
	CIAllowForkPipelinesToRunInParentProject bool     `json:"ci_allow_fork_pipelines_to_run_in_parent_project"`
	CIIdTokenSubClaimComponents              []string `json:"ci_id_token_sub_claim_components"`
	BuildGitStrategy                         string   `json:"build_git_strategy"`
	KeepLatestArtifact                       bool     `json:"keep_latest_artifact"`
	RestrictUserDefinedVariables             bool     `json:"restrict_user_defined_variables"`
	CIPipelineVariablesMinimumOverrideRole   string   `json:"ci_pipeline_variables_minimum_override_role"`
	RunnerTokenExpirationInterval            int      `json:"runner_token_expiration_interval"`
	GroupRunnersEnabled                      bool     `json:"group_runners_enabled"`
	ResourceGroupDefaultProcessMode          string   `json:"resource_group_default_process_mode"`
	AutoCancelPendingPipelines               string   `json:"auto_cancel_pending_pipelines"`
	BuildTimeout                             int      `json:"build_timeout"`
	AutoDevopsEnabled                        bool     `json:"auto_devops_enabled"`
	AutoDevopsDeployStrategy                 string   `json:"auto_devops_deploy_strategy"`
	CIPushRepositoryForJobTokenAllowed       bool     `json:"ci_push_repository_for_job_token_allowed"`
	RunnersToken                             string   `json:"runners_token"`
	CIConfigPath                             string   `json:"ci_config_path"`
	PublicJobs                               bool     `json:"public_jobs"`
	SharedWithGroups                         []struct {
		GroupID          int    `json:"group_id"`
		GroupName        string `json:"group_name"`
		GroupFullPath    string `json:"group_full_path"`
		GroupAccessLevel int    `json:"group_access_level"`
	} `json:"shared_with_groups"`
	OnlyAllowMergeIfPipelineSucceeds          bool     `json:"only_allow_merge_if_pipeline_succeeds"`
	AllowMergeOnSkippedPipeline               bool     `json:"allow_merge_on_skipped_pipeline"`
	RequestAccessEnabled                      bool     `json:"request_access_enabled"`
	OnlyAllowMergeIfAllDiscussionsAreResolved bool     `json:"only_allow_merge_if_all_discussions_are_resolved"`
	RemoveSourceBranchAfterMerge              bool     `json:"remove_source_branch_after_merge"`
	PrintingMergeRequestLinkEnabled           bool     `json:"printing_merge_request_link_enabled"`
	PrintingMergeRequestsLinkEnabled          bool     `json:"printing_merge_requests_link_enabled"`
	MergeMethod                               string   `json:"merge_method"`
	MergeRequestTitleRegex                    string   `json:"merge_request_title_regex"`
	MergeRequestTitleRegexDescription         string   `json:"merge_request_title_regex_description"`
	SquashOption                              string   `json:"squash_option"`
	EnforceAuthChecksOnUploads                bool     `json:"enforce_auth_checks_on_uploads"`
	SuggestionCommitMessage                   string   `json:"suggestion_commit_message"`
	MergeCommitTemplate                       string   `json:"merge_commit_template"`
	SquashCommitTemplate                      string   `json:"squash_commit_template"`
	IssueBranchTemplate                       string   `json:"issue_branch_template"`
	WarnAboutPotentiallyUnwantedCharacters    bool     `json:"warn_about_potentially_unwanted_characters"`
	AutocloseReferencedIssues                 bool     `json:"autoclose_referenced_issues"`
	MaxArtifactsSize                          int      `json:"max_artifacts_size"`
	ApprovalsBeforeMerge                      int      `json:"approvals_before_merge"`
	Mirror                                    bool     `json:"mirror"`
	ExternalAuthorizationClassificationLabel  string   `json:"external_authorization_classification_label"`
	RequirementsEnabled                       bool     `json:"requirements_enabled"`
	RequirementsAccessLevel                   string   `json:"requirements_access_level"`
	SecurityAndComplianceEnabled              bool     `json:"security_and_compliance_enabled"`
	SecretPushProtectionEnabled               bool     `json:"secret_push_protection_enabled"`
	PreReceiveSecretDetectionEnabled          bool     `json:"pre_receive_secret_detection_enabled"`
	ComplianceFrameworks                      []string `json:"compliance_frameworks"`
	IssuesTemplate                            string   `json:"issues_template"`
	MergeRequestsTemplate                     string   `json:"merge_requests_template"`
	CIRestrictPipelineCancellationRole        string   `json:"ci_restrict_pipeline_cancellation_role"`
	MergePipelinesEnabled                     bool     `json:"merge_pipelines_enabled"`
	MergeTrainsEnabled                        bool     `json:"merge_trains_enabled"`
	MergeTrainsSkipTrainAllowed               bool     `json:"merge_trains_skip_train_allowed"`
	OnlyAllowMergeIfAllStatusChecksPassed     bool     `json:"only_allow_merge_if_all_status_checks_passed"`
	AllowPipelineTriggerApproveDeployment     bool     `json:"allow_pipeline_trigger_approve_deployment"`
	PreventMergeWithoutJiraIssue              bool     `json:"prevent_merge_without_jira_issue"`
	DuoRemoteFlowsEnabled                     bool     `json:"duo_remote_flows_enabled"`
	DuoFoundationalFlowsEnabled               bool     `json:"duo_foundational_flows_enabled"`
	DuoSastFpDetectionEnabled                 bool     `json:"duo_sast_fp_detection_enabled"`
	WebBasedCommitSigningEnabled              bool     `json:"web_based_commit_signing_enabled"`
	SPPRepositoryPipelineAccess               bool     `json:"spp_repository_pipeline_access"`
	Permissions                               struct {
		ProjectAccess struct {
			AccessLevel       int `json:"access_level"`
			NotificationLevel int `json:"notification_level"`
		} `json:"project_access"`
		GroupAccess struct {
			AccessLevel       int `json:"access_level"`
			NotificationLevel int `json:"notification_level"`
		} `json:"group_access"`
	} `json:"permissions"`
	LicenseURL string `json:"license_url"`
	License    struct {
		Key       string `json:"key"`
		Name      string `json:"name"`
		Nickname  string `json:"nickname"`
		HTMLURL   string `json:"html_url"`
		SourceURL string `json:"source_url"`
	} `json:"license"`
	RepositoryStorage                string `json:"repository_storage"`
	MirrorUserID                     int    `json:"mirror_user_id"`
	MirrorTriggerBuilds              bool   `json:"mirror_trigger_builds"`
	OnlyMirrorProtectedBranches      bool   `json:"only_mirror_protected_branches"`
	MirrorOverwritesDivergedBranches bool   `json:"mirror_overwrites_diverged_branches"`
	Statistics                       struct {
		CommitCount           int `json:"commit_count"`
		StorageSize           int `json:"storage_size"`
		RepositorySize        int `json:"repository_size"`
		WikiSize              int `json:"wiki_size"`
		LfsObjectsSize        int `json:"lfs_objects_size"`
		JobArtifactsSize      int `json:"job_artifacts_size"`
		PipelineArtifactsSize int `json:"pipeline_artifacts_size"`
		PackagesSize          int `json:"packages_size"`
		SnippetsSize          int `json:"snippets_size"`
		UploadsSize           int `json:"uploads_size"`
		ContainerRegistrySize int `json:"container_registry_size"`
	} `json:"statistics"`
	ForkedFromProject   any  `json:"forked_from_project"`
	MRDefaultTargetSelf bool `json:"mr_default_target_self"`
}

type projectHookSchema struct {
	ID                        int              `json:"id"`
	URL                       string           `json:"url"`
	Name                      string           `json:"name"`
	Description               string           `json:"description"`
	ProjectID                 int              `json:"project_id"`
	PushEventsBranchFilter    string           `json:"push_events_branch_filter"`
	PushEvents                bool             `json:"push_events"`
	IssuesEvents              bool             `json:"issues_events"`
	ConfidentialIssuesEvents  bool             `json:"confidential_issues_events"`
	MergeRequestsEvents       bool             `json:"merge_requests_events"`
	TagPushEvents             bool             `json:"tag_push_events"`
	NoteEvents                bool             `json:"note_events"`
	ConfidentialNoteEvents    bool             `json:"confidential_note_events"`
	JobEvents                 bool             `json:"job_events"`
	PipelineEvents            bool             `json:"pipeline_events"`
	WikiPageEvents            bool             `json:"wiki_page_events"`
	DeploymentEvents          bool             `json:"deployment_events"`
	ReleasesEvents            bool             `json:"releases_events"`
	MilestoneEvents           bool             `json:"milestone_events"`
	FeatureFlagEvents         bool             `json:"feature_flag_events"`
	EnableSSLVerification     bool             `json:"enable_ssl_verification"`
	RepositoryUpdateEvents    bool             `json:"repository_update_events"`
	AlertStatus               string           `json:"alert_status"`
	DisabledUntil             *string          `json:"disabled_until"`
	URLVariables              []string         `json:"url_variables"`
	CreatedAt                 string           `json:"created_at"`
	ResourceAccessTokenEvents bool             `json:"resource_access_token_events"`
	CustomWebhookTemplate     string           `json:"custom_webhook_template"`
	CustomHeaders             []map[string]any `json:"custom_headers"`
}

type mergeRequestCommitSchema struct {
	ID               string              `json:"id"`
	ShortID          string              `json:"short_id"`
	CreatedAt        string              `json:"created_at"`
	ParentIDs        []string            `json:"parent_ids"`
	Title            string              `json:"title"`
	Message          string              `json:"message"`
	AuthorName       string              `json:"author_name"`
	AuthorEmail      string              `json:"author_email"`
	AuthoredDate     string              `json:"authored_date"`
	CommitterName    string              `json:"committer_name"`
	CommitterEmail   string              `json:"committer_email"`
	CommittedDate    string              `json:"committed_date"`
	Trailers         map[string]string   `json:"trailers"`
	ExtendedTrailers map[string][]string `json:"extended_trailers"`
	WebURL           string              `json:"web_url"`
}

type CreatedMergeRequest struct {
	IID    int32
	State  string
	WebURL string
}

type createMergeRequestBody struct {
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
}

type UpdateMergeRequestBody struct {
	AddLabels             *string  `json:"add_labels,omitempty"`
	AllowCollaboration    *bool    `json:"allow_collaboration,omitempty"`
	AllowMaintainerToPush *bool    `json:"allow_maintainer_to_push,omitempty"`
	AssigneeID            *int32   `json:"assignee_id,omitempty"`
	AssigneeIDs           *[]int32 `json:"assignee_ids,omitempty"`
	Description           *string  `json:"description,omitempty"`
	DiscussionLocked      *bool    `json:"discussion_locked,omitempty"`
	Labels                *string  `json:"labels,omitempty"`
	MergeAfter            *string  `json:"merge_after,omitempty"`
	MilestoneID           *int32   `json:"milestone_id,omitempty"`
	RemoveLabels          *string  `json:"remove_labels,omitempty"`
	RemoveSourceBranch    *bool    `json:"remove_source_branch,omitempty"`
	ReviewerIDs           *[]int32 `json:"reviewer_ids,omitempty"`
	Squash                *bool    `json:"squash,omitempty"`
	StateEvent            *string  `json:"state_event,omitempty"`
	TargetBranch          *string  `json:"target_branch,omitempty"`
	Title                 *string  `json:"title,omitempty"`
}

type MergeMergeRequestBody struct {
	AutoMerge                 *bool   `json:"auto_merge,omitempty"`
	MergeCommitMessage        *string `json:"merge_commit_message,omitempty"`
	MergeWhenPipelineSucceeds *bool   `json:"merge_when_pipeline_succeeds,omitempty"`
	SHA                       *string `json:"sha,omitempty"`
	ShouldRemoveSourceBranch  *bool   `json:"should_remove_source_branch,omitempty"`
	SquashCommitMessage       *string `json:"squash_commit_message,omitempty"`
	Squash                    *bool   `json:"squash,omitempty"`
}

func (b UpdateMergeRequestBody) HasChanges() bool {
	return b.AddLabels != nil ||
		b.AllowCollaboration != nil ||
		b.AllowMaintainerToPush != nil ||
		b.AssigneeID != nil ||
		b.AssigneeIDs != nil ||
		b.Description != nil ||
		b.DiscussionLocked != nil ||
		b.Labels != nil ||
		b.MergeAfter != nil ||
		b.MilestoneID != nil ||
		b.RemoveLabels != nil ||
		b.RemoveSourceBranch != nil ||
		b.ReviewerIDs != nil ||
		b.Squash != nil ||
		b.StateEvent != nil ||
		b.TargetBranch != nil ||
		b.Title != nil
}

type createdMergeRequestSchema struct {
	IID    int32  `json:"iid"`
	State  string `json:"state"`
	WebURL string `json:"web_url"`
}

type createProjectHookReqBody struct {
	URL                       string         `json:"url" validate:"required"`
	Name                      string         `json:"name,omitempty"`
	Description               string         `json:"description,omitempty"`
	Token                     *string        `json:"token,omitempty"`
	BranchFilterStrategy      *string        `json:"branch_filter_strategy,omitempty"`
	CustomWebhookTemplate     *string        `json:"custom_webhook_template,omitempty"`
	PushEventsBranchFilter    *string        `json:"push_events_branch_filter,omitempty"`
	ConfidentialIssuesEvents  bool           `json:"confidential_issues_events,omitempty"`
	ConfidentialNoteEvents    bool           `json:"confidential_note_events,omitempty"`
	DeploymentEvents          bool           `json:"deployment_events,omitempty"`
	EnableSSLVerification     bool           `json:"enable_ssl_verification,omitempty"`
	FeatureFlagEvents         bool           `json:"feature_flag_events,omitempty"`
	IssuesEvents              bool           `json:"issues_events,omitempty"`
	JobEvents                 bool           `json:"job_events,omitempty"`
	MergeRequestsEvents       bool           `json:"merge_requests_events,omitempty"`
	MilestoneEvents           bool           `json:"milestone_events,omitempty"`
	NoteEvents                bool           `json:"note_events,omitempty"`
	PipelineEvents            bool           `json:"pipeline_events,omitempty"`
	PushEvents                bool           `json:"push_events,omitempty"`
	ReleasesEvents            bool           `json:"releases_events,omitempty"`
	ResourceAccessTokenEvents bool           `json:"resource_access_token_events,omitempty"`
	TagPushEvents             bool           `json:"tag_push_events,omitempty"`
	WikiPageEvents            bool           `json:"wiki_page_events,omitempty"`
	ResourceDeployTokenEvents bool           `json:"resource_deploy_token_events,omitempty"`
	CustomVariables           []keyValuePair `json:"custom_variables,omitempty"`
	CustomHeaders             []keyValuePair `json:"custom_headers,omitempty"`
}
