package merge_requests

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type FinishMergeRequestEndpoint struct{}

func (FinishMergeRequestEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests/{mrId}"
}

func (FinishMergeRequestEndpoint) GetMethod() string { return http.MethodPut }
func (FinishMergeRequestEndpoint) GetSummary() string {
	return "Close or merge merge request"
}

func (FinishMergeRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.FinishMergeRequestBody, pkg.None],
) httplib.Response[pkg.None] {
	pullRequest := httplib.Resolve[db.PullRequest](req.Ctx)
	repository := httplib.Resolve[db.Repository](req.Ctx)

	if repository.GithostType != db.GithostTypeGitlab {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Merge request finish is only supported for GitLab repositories"},
		}
	}

	var s gitlab.GitLabService
	if !integrations.IsRepositoryActive(repository) || !repository.SecretKey.Valid {
		me := httplib.Resolve[db.User](req.Ctx)
		account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
			UserID:   me.ID,
			Provider: "gitlab",
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrForbidden[pkg.None]("Cannot finish merge request")
			}
			return httplib.ErrInternal[pkg.None](err)
		}
		s = gitlab.GitLabService{BaseUrl: repository.GithostUrl, OAuthToken: account.AccessToken}
	} else {
		s = gitlab.GitLabService{BaseUrl: repository.GithostUrl, PrivateToken: repository.SecretKey.String}
	}

	var remoteState string
	switch req.Body.Action {
	case "close":
		stateEvent := "close"
		mr, err := s.UpdateMergeRequest(repository.InternalID, pullRequest.ExternalPrNumber, gitlab.UpdateMergeRequestBody{StateEvent: &stateEvent})
		if err != nil {
			return mapFinishMergeRequestError(err)
		}
		remoteState = mr.State
	case "merge":
		mr, err := s.MergeMergeRequest(repository.InternalID, pullRequest.ExternalPrNumber, gitlab.MergeMergeRequestBody{})
		if err != nil {
			return mapFinishMergeRequestError(err)
		}
		remoteState = mr.State
	default:
		return httplib.ErrUnprocessable[pkg.None]("action must be close or merge")
	}

	if err := dblib.Queries().UpdatePullRequestState(req.Ctx, db.UpdatePullRequestStateParams{
		ID:    pullRequest.ID,
		State: remoteState,
	}); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	if pullRequest.Task.Valid {
		me := httplib.Resolve[db.User](req.Ctx)
		finishState := db.PrFinishStateClosed
		if req.Body.Action == "merge" {
			finishState = db.PrFinishStateMerged
		}
		if err := dblib.Queries().CreatePRFinishEvent(req.Ctx, db.CreatePRFinishEventParams{
			Task:      pullRequest.Task,
			Pr:        pullRequest.ID,
			Initiator: me.ID,
			State:     finishState,
		}); err != nil {
			return httplib.ErrInternal[pkg.None](err)
		}
	}

	InvalidateMRDiffCache(repository.InternalID, pullRequest.ExternalPrNumber)
	InvalidateMRCommitsCache(repository.InternalID, pullRequest.ExternalPrNumber)
	InvalidateMRListCache(repository.InternalID)

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}

func mapFinishMergeRequestError(err error) httplib.Response[pkg.None] {
	if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
		return httplib.ErrForbidden[pkg.None](err.Error())
	}
	if errors.As(err, &gitlab.ProjectNotFoundError{}) {
		return httplib.ErrNotFound[pkg.None](err.Error())
	}
	if errors.As(err, &gitlab.AccessDeniedError{}) {
		return httplib.ErrForbidden[pkg.None](err.Error())
	}
	if errors.As(err, &gitlab.MergeRequestMethodNotAllowedError{}) {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusMethodNotAllowed,
			Message:    httplib.ResponseMessage{Code: "method-not-allowed", Text: err.Error()},
		}
	}
	if errors.As(err, &gitlab.MergeRequestShaMismatchError{}) {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusConflict,
			Message:    httplib.ResponseMessage{Code: "conflict", Text: err.Error()},
		}
	}
	if errors.As(err, &gitlab.MergeRequestFailedError{}) {
		return httplib.Response[pkg.None]{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    httplib.ResponseMessage{Code: "unprocessable-entity", Text: err.Error()},
		}
	}
	return httplib.ErrInternal[pkg.None](err)
}
