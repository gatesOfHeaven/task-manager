package gitlab

import (
	"fmt"
	"net/http"
)

type GitLabService struct {
	BaseUrl      string // https://gitlab.com/api/v4
	ProjectId    string
	PrivateToken string
}

func (s GitLabService) FetchRepoInfo() (projectSchema, error) {
	return gitLabClient[projectSchema]{
		URI:    fmt.Sprintf("projects/%s", s.ProjectId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) CreateWebhook(reqBody createProjectHookReqBody) (projectHookSchema, error) {
	return gitLabClient[projectHookSchema]{
		URI:    fmt.Sprintf("projects/%s/hooks", s.ProjectId),
		Method: http.MethodPost,
		Body:   reqBody,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) FetchWebhooks() ([]projectHookSchema, error) {
	return gitLabClient[[]projectHookSchema]{
		URI:    fmt.Sprintf("projects/%s/hooks", s.ProjectId),
		Method: http.MethodGet,
		s:      s,
	}.DoWithoutMetadata()
}

func (s GitLabService) DeleteWebhook(hookId int) (bool, error) {
	res, err := gitLabClient[any]{
		URI:    fmt.Sprintf("projects/%s/hooks/%d", s.ProjectId, hookId),
		Method: http.MethodDelete,
		s:      s,
	}.Do()
	return res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusNotFound, err
}
