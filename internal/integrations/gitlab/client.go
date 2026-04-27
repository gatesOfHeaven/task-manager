package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"task-manager/pkg/httplib"
)

type gitLabClient[T any] struct {
	URI    string
	Method string
	Body   any
	s      GitLabService
}

func (c gitLabClient[T]) Do() (httplib.Response[T], error) {
	res, err := httplib.Client[T]{
		URI:     fmt.Sprintf("%s/api/v4/%s", c.s.BaseUrl, strings.TrimPrefix(c.URI, "/")),
		Method:  c.Method,
		Body:    c.Body,
		Headers: c.s.authHeaders(),
	}.Do()
	if res.StatusCode == http.StatusUnauthorized {
		logger(c.s).warn().Msg("GitLab access token is invalid")
		return res, InvalidPrivateTokenError{}
	}
	if res.StatusCode == http.StatusForbidden {
		logger(c.s).warn().Msg("GitLab access denied - insufficient permissions")
		return res, AccessDeniedError{}
	}
	if res.StatusCode == http.StatusNotFound {
		logger(c.s).warn().Msg("GitLab project not found")
		return res, ProjectNotFoundError{}
	}
	return res, err
}

func (c gitLabClient[T]) DoWithoutMetadata() (T, error) {
	res, err := c.Do()
	return res.Data, err
}
