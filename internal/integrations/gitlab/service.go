package gitlab

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"task-manager/pkg"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
)

const WEBHOOK_SECRET_HEADER = "X-GitLab-Secret"
const WEBHOOK_HOST_HEADER = "X-GitLab-Host"
const WEBHOOK_NAME_PREFIX = "StackView Integration"
const WEBHOOK_DESCRIPTION = "Webhook for StackView integration - automatically created, do not delete or modify"
const WEBHOOK_PUSH_STRATEGY = "all_branches"

type GitLabService struct {
	BaseUrl      string // https://gitlab.com
	PrivateToken string
	OAuthToken   string
	RepoId       int32
}

func (s GitLabService) authHeaders() map[string]string {
	h := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
	if s.OAuthToken != "" {
		h["Authorization"] = "Bearer " + s.OAuthToken
	} else {
		h["Private-Token"] = s.PrivateToken
	}
	return h
}

func (s GitLabService) FetchMemberProjects() ([]projectSchema, error) {
	projects, err := gitLabClient[[]projectSchema]{
		URI:    "projects?membership=true&per_page=100",
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Msg("Failed to fetch GitLab member projects")
		return nil, err
	}
	return projects, nil
}

func (s GitLabService) FetchMergeRequests(repoID int32, p MRListParams) ([]mergeRequestListItemSchema, error) {
	q := url.Values{}
	if p.State != "" {
		q.Set("state", p.State)
	}
	if p.IIDs != "" {
		for _, id := range strings.Split(p.IIDs, ",") {
			id = strings.TrimSpace(id)
			if id != "" {
				q.Add("iids[]", id)
			}
		}
	}
	if p.Milestone != "" {
		q.Set("milestone", p.Milestone)
	}
	if p.Labels != "" {
		q.Set("labels", p.Labels)
	}
	if p.MyReactionEmoji != "" {
		q.Set("my_reaction_emoji", p.MyReactionEmoji)
	}
	uri := fmt.Sprintf("projects/%d/merge_requests", repoID)
	if encoded := q.Encode(); encoded != "" {
		uri += "?" + encoded
	}
	mrs, err := gitLabClient[[]mergeRequestListItemSchema]{
		URI:    uri,
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Int32("repoId", repoID).Msg("Failed to fetch GitLab merge requests")
		return nil, err
	}
	return mrs, nil
}

func (s GitLabService) BindWebhooks(repo projectSchema) error {
	pushHook, err := s.createWebhook(createProjectHookReqBody{URL: "/api/v1/gitlab/webhooks/push", Name: "Push", PushEvents: true})
	log := logger(s)
	if err != nil {
		log.error(err).Msg("Failed to create GitLab Push webhook")
		return err
	}
	log.info().Int("hookId", pushHook.ID).Msg("GitLab Push webhook created")

	mrHook, err := s.createWebhook(createProjectHookReqBody{URL: "/api/v1/gitlab/webhooks/mr", Name: "MR", MergeRequestsEvents: true})
	if err != nil {
		log.error(err).Msg("Failed to create GitLab MR webhook")
		return err
	}

	log.info().Int("hookId", mrHook.ID).Msg("GitLab MR webhook created")
	return nil
}

func (s *GitLabService) FetchRepoInfo() (projectSchema, error) {
	repos, err := gitLabClient[[]projectSchema]{URI: "projects?membership=true", Method: http.MethodGet, s: *s}.DoWithoutMetadata()
	if err != nil {
		logger(*s).error(err).Msg("Failed to fetch GitLab repository details")
		return projectSchema{}, err
	}
	if len(repos) == 0 {
		logger(*s).error(err).Msg("GitLab repository not found for the provided credentials")
		return projectSchema{}, ProjectNotFoundError{}
	}
	repo := repos[0]
	s.RepoId = repo.ID
	logger(*s).info().
		Int32("repoId", repo.ID).
		Str("repoName", repo.Name).
		Str("ownerUsername", repo.Owner.Username).
		Msg("Successfully bound to GitLab repository")
	return repos[0], nil
}

func (s GitLabService) FetchRepoInfoByID(repoId int32) (projectSchema, error) {
	repo, err := gitLabClient[projectSchema]{
		URI:    fmt.Sprintf("projects/%d", repoId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Int32("repoId", repoId).Msg("Failed to fetch GitLab repository details by ID")
		return projectSchema{}, err
	}
	logger(s).info().
		Int32("repoId", repo.ID).
		Str("repoName", repo.Name).
		Msg("Successfully fetched GitLab repository info by ID")
	return repo, nil
}

func (s GitLabService) createWebhook(reqBody createProjectHookReqBody) (projectHookSchema, error) {
	if !strings.HasPrefix(reqBody.URL, envlib.AppConfig.API_URL) {
		reqBody.URL = fmt.Sprintf("%s/%s", envlib.AppConfig.API_URL, strings.TrimPrefix(reqBody.URL, "/"))
	}
	if !strings.HasPrefix(reqBody.Name, WEBHOOK_NAME_PREFIX) {
		reqBody.Name = fmt.Sprintf("%s - %s", WEBHOOK_NAME_PREFIX, strings.Trim(reqBody.Name, " "))
	}
	reqBody.Description = WEBHOOK_DESCRIPTION
	reqBody.BranchFilterStrategy = pkg.Ptr(WEBHOOK_PUSH_STRATEGY)
	reqBody.CustomHeaders = []keyValuePair{
		{Key: WEBHOOK_SECRET_HEADER, Value: s.PrivateToken},
		{Key: WEBHOOK_HOST_HEADER, Value: s.BaseUrl},
	}
	return gitLabClient[projectHookSchema]{
		URI:    fmt.Sprintf("projects/%d/hooks", s.RepoId),
		Method: http.MethodPost,
		Body:   reqBody,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) fetchWebhooks() ([]projectHookSchema, error) {
	return gitLabClient[[]projectHookSchema]{
		URI:    fmt.Sprintf("projects/%d/hooks", s.RepoId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) deleteWebhook(hookId int) (bool, error) {
	res, err := gitLabClient[any]{
		URI:    fmt.Sprintf("projects/%d/hooks/%d", s.RepoId, hookId),
		Method: http.MethodDelete,
		s:      s,
	}.Do()
	return res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusNotFound, err
}

func (s GitLabService) CreateMergeRequest(sourceBranch, targetBranch, title, description string) (CreatedMergeRequest, error) {
	mr, err := gitLabClient[createdMergeRequestSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests", s.RepoId),
		Method: http.MethodPost,
		Body: createMergeRequestBody{
			SourceBranch: sourceBranch,
			TargetBranch: targetBranch,
			Title:        title,
			Description:  description,
		},
		s: s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Msg("Failed to create GitLab merge request")
		return CreatedMergeRequest{}, err
	}
	return CreatedMergeRequest{
		IID:    mr.IID,
		State:  mr.State,
		WebURL: mr.WebURL,
	}, nil
}

func (s GitLabService) UpdateMergeRequest(repoID int32, mergeRequestIID int32, body UpdateMergeRequestBody) (MergeRequestMetadata, error) {
	if !body.HasChanges() {
		return MergeRequestMetadata{}, fmt.Errorf("at least one merge request field must be provided")
	}

	mr, err := gitLabClient[mergeRequestMetadataSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests/%d", repoID, mergeRequestIID),
		Method: http.MethodPut,
		Body:   body,
		s:      s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Int32("repoId", repoID).Int32("iid", mergeRequestIID).Msg("Failed to update GitLab merge request")
		return MergeRequestMetadata{}, err
	}

	return MergeRequestMetadata{
		ProjectID:       mr.ProjectID,
		MergeRequestIID: mr.IID,
		Title:           mr.Title,
		Description:     mr.Description,
		SourceBranch:    mr.SourceBranch,
		TargetBranch:    mr.TargetBranch,
		State:           mr.State,
		Draft:           mr.Draft,
		WebURL:          mr.WebURL,
		AuthorName:      mr.Author.Name,
		AuthorUsername:  mr.Author.Username,
		UpdatedAt:       mr.UpdatedAt,
		CreatedAt:       mr.CreatedAt,
	}, nil
}

func (s GitLabService) MergeMergeRequest(repoID int32, mergeRequestIID int32, body MergeMergeRequestBody) (MergeRequestMetadata, error) {
	res, err := gitLabClient[mergeRequestMetadataSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests/%d/merge", repoID, mergeRequestIID),
		Method: http.MethodPut,
		Body:   body,
		s:      s,
	}.Do()
	if err != nil {
		logger(s).error(err).Int32("repoId", repoID).Int32("iid", mergeRequestIID).Msg("Failed to merge GitLab merge request")
		switch res.StatusCode {
		case http.StatusMethodNotAllowed:
			return MergeRequestMetadata{}, MergeRequestMethodNotAllowedError{}
		case http.StatusConflict:
			return MergeRequestMetadata{}, MergeRequestShaMismatchError{}
		case http.StatusUnprocessableEntity:
			return MergeRequestMetadata{}, MergeRequestFailedError{}
		default:
			return MergeRequestMetadata{}, err
		}
	}

	mr := res.Data
	return MergeRequestMetadata{
		ProjectID:       mr.ProjectID,
		MergeRequestIID: mr.IID,
		Title:           mr.Title,
		Description:     mr.Description,
		SourceBranch:    mr.SourceBranch,
		TargetBranch:    mr.TargetBranch,
		State:           mr.State,
		Draft:           mr.Draft,
		WebURL:          mr.WebURL,
		AuthorName:      mr.Author.Name,
		AuthorUsername:  mr.Author.Username,
		UpdatedAt:       mr.UpdatedAt,
		CreatedAt:       mr.CreatedAt,
	}, nil
}

func (s GitLabService) FetchMergeRequestCommits(repoID int32, iid int32) ([]MergeRequestCommit, error) {
	raw, err := gitLabClient[[]mergeRequestCommitSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests/%d/commits", repoID, iid),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Int32("repoId", repoID).Int32("iid", iid).Msg("Failed to fetch GitLab MR commits")
		return nil, err
	}

	commits := make([]MergeRequestCommit, 0, len(raw))
	for _, c := range raw {
		commits = append(commits, MergeRequestCommit{
			ID:               c.ID,
			ShortID:          c.ShortID,
			CreatedAt:        c.CreatedAt,
			ParentIDs:        c.ParentIDs,
			Title:            c.Title,
			Message:          c.Message,
			AuthorName:       c.AuthorName,
			AuthorEmail:      c.AuthorEmail,
			AuthoredDate:     c.AuthoredDate,
			CommitterName:    c.CommitterName,
			CommitterEmail:   c.CommitterEmail,
			CommittedDate:    c.CommittedDate,
			Trailers:         c.Trailers,
			ExtendedTrailers: c.ExtendedTrailers,
			WebURL:           c.WebURL,
		})
	}
	return commits, nil
}

func (s GitLabService) fetchMergeRequestMetadata(repoID int32, iid int32) (mergeRequestMetadataSchema, error) {
	return gitLabClient[mergeRequestMetadataSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests/%d", repoID, iid),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) fetchMergeRequestDiffs(repoID int32, iid int32) ([]mergeRequestDiffSchema, error) {
	return gitLabClient[[]mergeRequestDiffSchema]{
		URI:    fmt.Sprintf("projects/%d/merge_requests/%d/diffs", repoID, iid),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) FetchMergeRequestMetadata(repoID int32, iid int32) (MergeRequestMetadata, error) {
	mr, err := s.fetchMergeRequestMetadata(repoID, iid)
	if err != nil {
		return MergeRequestMetadata{}, err
	}

	return MergeRequestMetadata{
		ProjectID:       mr.ProjectID,
		MergeRequestIID: mr.IID,
		Title:           mr.Title,
		Description:     mr.Description,
		SourceBranch:    mr.SourceBranch,
		TargetBranch:    mr.TargetBranch,
		State:           mr.State,
		Draft:           mr.Draft,
		WebURL:          mr.WebURL,
		AuthorName:      mr.Author.Name,
		AuthorUsername:  mr.Author.Username,
		UpdatedAt:       mr.UpdatedAt,
		CreatedAt:       mr.CreatedAt,
	}, nil
}

func (s GitLabService) FetchMergeRequestDiffFiles(repoID int32, iid int32) ([]MergeRequestDiffFile, error) {
	diffs, err := s.fetchMergeRequestDiffs(repoID, iid)
	if err != nil {
		return nil, err
	}

	files := make([]MergeRequestDiffFile, 0, len(diffs))
	for _, d := range diffs {
		files = append(files, MergeRequestDiffFile{
			OldPath:       d.OldPath,
			NewPath:       d.NewPath,
			NewFile:       d.NewFile,
			RenamedFile:   d.RenamedFile,
			DeletedFile:   d.DeletedFile,
			GeneratedFile: d.GeneratedFile,
			Collapsed:     d.Collapsed,
			TooLarge:      d.TooLarge,
			Diff:          d.Diff,
		})
	}

	return files, nil
}

func (s GitLabService) FetchMergeRequestRawDiff(repoID int32, iid int32) (string, error) {
	headers := s.authHeaders()
	headers["Accept"] = "text/plain"
	rawDiff, _, err := httplib.DoRaw(
		http.MethodGet,
		fmt.Sprintf("%s/api/v4/projects/%d/merge_requests/%d/raw_diffs", s.BaseUrl, repoID, iid),
		headers,
	)
	return rawDiff, err
}

func (s GitLabService) FetchMergeRequestContext(repoID int32, iid int32) (MergeRequestContext, error) {
	meta, err := s.FetchMergeRequestMetadata(repoID, iid)
	if err != nil {
		return MergeRequestContext{}, err
	}

	files, err := s.FetchMergeRequestDiffFiles(repoID, iid)
	if err != nil {
		return MergeRequestContext{}, err
	}

	rawDiff, err := s.FetchMergeRequestRawDiff(repoID, iid)
	if err != nil {
		return MergeRequestContext{}, err
	}

	return MergeRequestContext{
		ProjectID:       meta.ProjectID,
		MergeRequestIID: meta.MergeRequestIID,
		Title:           meta.Title,
		Description:     meta.Description,
		SourceBranch:    meta.SourceBranch,
		TargetBranch:    meta.TargetBranch,
		Overflow:        false,
		Files:           files,
		RawDiff:         rawDiff,
	}, nil
}
