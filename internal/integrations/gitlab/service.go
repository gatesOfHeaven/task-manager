package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"task-manager/pkg/envlib"
)

const WEBHOOK_SECRET_HEADER = "X-GitLab-Secret"
const WEBHOOK_HOST_HEADER = "X-GitLab-Host"
const WEBHOOK_NAME_PREFIX = "StackView Integration"
const WEBHOOK_DESCRIPTION = "Webhook for StackView integration - automatically created, do not delete or modify"

type GitLabService struct {
	BaseUrl      string // https://gitlab.com
	PrivateToken string
	RepoId       int32
}

func (s GitLabService) BindWebhooks(repo projectSchema) error {
	pushHook, err := s.createWebhook(createProjectHookReqBody{URL: "/api/v1/webhooks/push", Name: "Push", PushEvents: true})
	if err != nil {
		logger(s).error(err).Msg("Failed to create GitLab Push webhook")
		return err
	}
	logger(s).info().Int("hookId", pushHook.ID).Msg("GitLab Push webhook created")

	mrHook, err := s.createWebhook(createProjectHookReqBody{URL: "/api/v1/webhooks/mr", Name: "MR", MergeRequestsEvents: true})
	if err != nil {
		logger(s).error(err).Msg("Failed to create GitLab MR webhook")
		return err
	}

	logger(s).info().Int("hookId", mrHook.ID).Msg("GitLab MR webhook created")
	return nil
}

func (s GitLabService) FetchRepoInfo() (projectSchema, error) {
	repos, err := gitLabClient[[]projectSchema]{URI: "projects?membership=true", Method: http.MethodGet, s: s}.DoWithoutMetadata()
	if err != nil {
		logger(s).error(err).Msg("Failed to fetch GitLab repository details")
		return projectSchema{}, err
	}
	if len(repos) == 0 {
		logger(s).error(err).Msg("GitLab repository not found for the provided credentials")
		return projectSchema{}, ProjectNotFoundError{}
	}
	repo := repos[0]
	s.RepoId = repo.ID
	logger(s).info().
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
	if !strings.HasPrefix(reqBody.URL, envlib.AppURL) {
		reqBody.URL = fmt.Sprintf("%s/%s", envlib.AppURL, strings.TrimPrefix(reqBody.URL, "/"))
	}
	if !strings.HasPrefix(reqBody.Name, WEBHOOK_NAME_PREFIX) {
		reqBody.Name = fmt.Sprintf("%s - %s", WEBHOOK_NAME_PREFIX, strings.Trim(reqBody.Name, " "))
	}
	reqBody.Description = WEBHOOK_DESCRIPTION
	reqBody.CustomHeaders = []keyValuePair{
		{Key: WEBHOOK_SECRET_HEADER, Value: s.PrivateToken},
		{Key: WEBHOOK_HOST_HEADER,   Value: s.BaseUrl},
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
