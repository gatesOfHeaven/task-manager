package merge_requests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"
	"time"
)

const mrCommitsCacheTTL = 24 * time.Hour

func mrCommitsCacheKey(repoInternalID int32, mrIid int32) string {
	return fmt.Sprintf("mr_commits:%d:%d", repoInternalID, mrIid)
}

func InvalidateMRCommitsCache(repoInternalID int32, mrIid int32) {
	redislib.Client.Del(context.Background(), mrCommitsCacheKey(repoInternalID, mrIid))
}

type MRCommitsPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId"    validate:"required,uuid"`
	MrIid     int    `path:"mrIid"     validate:"required"`
}

type GetMergeRequestCommitsEndpoint struct{}

func (GetMergeRequestCommitsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests/{mrIid}/commits"
}
func (GetMergeRequestCommitsEndpoint) GetMethod() string  { return http.MethodGet }
func (GetMergeRequestCommitsEndpoint) GetSummary() string { return "Get merge request commits" }

func (GetMergeRequestCommitsEndpoint) Handle(
	req httplib.Request[MRCommitsPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.MergeRequestCommitResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[[]schemas.MergeRequestCommitResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Merge request commits are only supported for GitLab repositories"},
			Data:       pkg.Zero[[]schemas.MergeRequestCommitResponse](),
		}
	}

	iid := int32(req.PathParams.MrIid)
	cacheKey := mrCommitsCacheKey(existing.InternalID, iid)

	if cached, err := redislib.Client.Get(req.Ctx, cacheKey).Bytes(); err == nil {
		var resp []schemas.MergeRequestCommitResponse
		if json.Unmarshal(cached, &resp) == nil {
			return httplib.Response[[]schemas.MergeRequestCommitResponse]{
				StatusCode: http.StatusOK,
				Message:    httplib.ResponseMessage{Code: "success", Text: "Merge request commits fetched"},
				Data:       resp,
			}
		}
	}

	var s gitlab.GitLabService
	isOAuth := !existing.SecretKey.Valid

	if isOAuth {
		me := httplib.Resolve[db.User](req.Ctx)
		account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
			UserID:   me.ID,
			Provider: "gitlab",
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrUnauthorized[[]schemas.MergeRequestCommitResponse]("gitlab-not-connected")
			}
			return httplib.ErrInternal[[]schemas.MergeRequestCommitResponse](err)
		}
		s = gitlab.GitLabService{
			BaseUrl:    existing.GithostUrl,
			OAuthToken: account.AccessToken,
		}
	} else {
		s = gitlab.GitLabService{
			BaseUrl:      existing.GithostUrl,
			PrivateToken: existing.SecretKey.String,
		}
	}

	commits, err := s.FetchMergeRequestCommits(existing.InternalID, iid)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrForbidden[[]schemas.MergeRequestCommitResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[[]schemas.MergeRequestCommitResponse](err.Error())
		}
		return httplib.ErrInternal[[]schemas.MergeRequestCommitResponse](err)
	}

	resp := make([]schemas.MergeRequestCommitResponse, 0, len(commits))
	for _, c := range commits {
		resp = append(resp, schemas.MergeRequestCommitResponse{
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

	if b, err := json.Marshal(resp); err == nil {
		redislib.Client.Set(context.Background(), cacheKey, b, mrCommitsCacheTTL)
	}

	return httplib.Response[[]schemas.MergeRequestCommitResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Merge request commits fetched"},
		Data:       resp,
	}
}
