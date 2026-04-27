package merge_requests

import (
	"errors"
	"net/http"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type EditMergeRequestEndpoint struct{}

func (EditMergeRequestEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests/{mrId}"
}

func (EditMergeRequestEndpoint) GetMethod() string { return http.MethodPatch }
func (EditMergeRequestEndpoint) GetSummary() string {
	return "Edit merge request title and description"
}

func (EditMergeRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.EditMergeRequestBody, pkg.None],
) httplib.Response[pkg.None] {
	title := strings.TrimSpace(req.Body.Title)
	description := strings.TrimSpace(req.Body.Description)
	if title == "" && description == "" {
		return httplib.ErrUnprocessable[pkg.None]("At least one field (title or description) must be provided")
	}

	pullRequest := httplib.Resolve[db.PullRequest](req.Ctx)
	repository := httplib.Resolve[db.Repository](req.Ctx)

	if repository.GithostType == db.GithostTypeGitlab {
		var s gitlab.GitLabService
		if !integrations.IsRepositoryActive(repository) || !repository.SecretKey.Valid {
			me := httplib.Resolve[db.User](req.Ctx)
			account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
				UserID:   me.ID,
				Provider: "gitlab",
			})
			if err != nil {
				if dblib.NoRowsErr(err) {
					return httplib.ErrForbidden[pkg.None]("Cannot edit merge request")
				}
				return httplib.ErrInternal[pkg.None](err)
			}
			s = gitlab.GitLabService{BaseUrl: repository.GithostUrl, OAuthToken: account.AccessToken}
		} else {
			s = gitlab.GitLabService{BaseUrl: repository.GithostUrl, PrivateToken: repository.SecretKey.String}
		}

		updateBody := gitlab.UpdateMergeRequestBody{}
		if title != "" {
			updateBody.Title = &title
		}
		if description != "" {
			updateBody.Description = &description
		}

		mr, err := s.UpdateMergeRequest(repository.InternalID, pullRequest.ExternalPrNumber, updateBody)
		if err != nil {
			if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
				return httplib.ErrForbidden[pkg.None](err.Error())
			}
			if errors.As(err, &gitlab.ProjectNotFoundError{}) {
				return httplib.ErrNotFound[pkg.None](err.Error())
			}
			if errors.As(err, &gitlab.AccessDeniedError{}) {
				return httplib.ErrForbidden[pkg.None](err.Error())
			}
			return httplib.ErrInternal[pkg.None](err)
		}

		title = mr.Title
		if updateBody.Description != nil {
			description = mr.Description
		}
	}

	rowsAffected, err := dblib.Queries().UpdatePullRequestEditableFields(req.Ctx, db.UpdatePullRequestEditableFieldsParams{
		ID:          pullRequest.ID,
		Repository:  repository.ID,
		Name:        title,
		Description: description,
	})
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	if rowsAffected == 0 {
		return httplib.ErrNotFound[pkg.None]("Merge request not found")
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
