package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type gitLabClient[T any] struct {
	URI    string
	Method string
	Body   any
	s      GitLabService
}

func (c gitLabClient[T]) Do() (httplib.Response[T], error) {
	res, err := httplib.Client[T]{
		URI: fmt.Sprintf("%s/%s", c.s.BaseUrl, strings.TrimPrefix(c.URI, "/")),
		Method: c.Method,
		Body: c.Body,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Accept":        "application/json",
			"Private-Token": c.s.PrivateToken,
		},
	}.Do()
	if res.StatusCode == http.StatusUnauthorized {
		loglib.Logger.Warn().
			Str("gitHost", c.s.BaseUrl).
			Str("projectId", c.s.ProjectId).
			Str("privateToken", c.s.PrivateToken).
			Msg("GitLab access token is invalid")
		return res, InvalidPrivateTokenError{}
	}
	return res, err
}

func (c gitLabClient[T]) DoWithoutMetadata() (T, error) {
	res, err := c.Do()
	return res.Data, err
}

type InvalidPrivateTokenError struct {}
func (e InvalidPrivateTokenError) Error() string {
	return "Invalid GitLab private token"
}