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
		URI:    fmt.Sprintf("%s/api/v4/%s", c.s.BaseUrl, strings.TrimPrefix(c.URI, "/")),
		Method: c.Method,
		Body:   c.Body,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Accept":        "application/json",
			"Private-Token": c.s.PrivateToken,
		},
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

type InvalidPrivateTokenError struct{}
func (e InvalidPrivateTokenError) Error() string {
	return "Invalid GitLab private token"
}

type ProjectNotFoundError struct{}
func (e ProjectNotFoundError) Error() string {
	return "GitLab project not found"
}

type AccessDeniedError struct{}
func (e AccessDeniedError) Error() string {
	return "Provide maintainer-level access for the Access Token"
}
