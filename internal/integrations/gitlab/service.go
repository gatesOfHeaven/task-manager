package gitlab

import (
	"fmt"
	"net/http"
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

	pushHook, err := s.createWebhook(createProjectHookReqBody{
		URL:           fmt.Sprintf("%s/api/v1/webhooks/push", envlib.AppURL),
		Name:          fmt.Sprintf("%s - Push", WEBHOOK_NAME_PREFIX),
		Description:   WEBHOOK_DESCRIPTION,
		PushEvents:    true,
		CustomHeaders: []keyValuePair{{Key: WEBHOOK_SECRET_HEADER, Value: s.PrivateToken}},
	})
	if err != nil {
		logger(s).error(err).Msg("Failed to create GitLab Push webhook")
		return err
	}
	logger(s).info().Int("hookId", pushHook.ID).Msg("GitLab Push webhook created")

	mrHook, err := s.createWebhook(createProjectHookReqBody{
		URL:                 fmt.Sprintf("%s/api/v1/webhooks/mr", envlib.AppURL),
		Name:                fmt.Sprintf("%s - MR", WEBHOOK_NAME_PREFIX),
		Description:         WEBHOOK_DESCRIPTION,
		MergeRequestsEvents: true,
		CustomHeaders:       []keyValuePair{{Key: WEBHOOK_SECRET_HEADER, Value: s.PrivateToken}},
	})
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
