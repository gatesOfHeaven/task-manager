package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"task-manager/pkg/envlib"
)

const WEBHOOK_SECRET_HEADER = "X-GitLab-Secret"
const WEBHOOK_NAME_PREFIX = "StackView Integration"
const WEBHOOK_DESCRIPTION = "Webhook for StackView integration - automatically created, do not delete or modify"

type GitLabService struct {
	BaseUrl      string // https://gitlab.com/api/v4
	ProjectId    string
	PrivateToken string
}

func (s GitLabService) BindRepo() error {
	repoDetails, err := s.fetchRepoInfo()
	if err != nil {
		logger(s).error(err).Msg("Failed to fetch GitLab repository details")
		return err
	}
	logger(s).info().
		Str("repoName", repoDetails.Name).
		Str("ownerUsername", repoDetails.Owner.Username).
		Msg("Successfully bound to GitLab repository")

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

func (s GitLabService) fetchRepoInfo() (projectSchema, error) {
	return gitLabClient[projectSchema]{
		URI:    fmt.Sprintf("projects/%s", s.ProjectId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) createWebhook(reqBody createProjectHookReqBody) (projectHookSchema, error) {
	if !strings.HasPrefix(reqBody.URL, envlib.AppURL) {
		reqBody.URL = fmt.Sprintf("%s/%s", envlib.AppURL, strings.TrimPrefix(reqBody.URL, "/"))
	}
	if !strings.HasPrefix(reqBody.Name, WEBHOOK_NAME_PREFIX) {
		reqBody.Name = fmt.Sprintf("%s - %s", WEBHOOK_NAME_PREFIX, strings.Trim(reqBody.Name, " "))
	}
	reqBody.Description = WEBHOOK_DESCRIPTION
	reqBody.CustomHeaders = []keyValuePair{{Key: WEBHOOK_SECRET_HEADER, Value: s.PrivateToken}}
	return gitLabClient[projectHookSchema]{
		URI:    fmt.Sprintf("projects/%s/hooks", s.ProjectId),
		Method: http.MethodPost,
		Body:   reqBody,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) fetchWebhooks() ([]projectHookSchema, error) {
	return gitLabClient[[]projectHookSchema]{
		URI:    fmt.Sprintf("projects/%s/hooks", s.ProjectId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) deleteWebhook(hookId int) (bool, error) {
	res, err := gitLabClient[any]{
		URI:    fmt.Sprintf("projects/%s/hooks/%d", s.ProjectId, hookId),
		Method: http.MethodDelete,
		s:      s,
	}.Do()
	return res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusNotFound, err
}
