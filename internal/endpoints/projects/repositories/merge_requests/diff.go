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

const mrDiffCacheTTL = 24 * time.Hour

func mrDiffCacheKey(repoInternalID int32, mrIid int32) string {
	return fmt.Sprintf("mr_diff:%d:%d", repoInternalID, mrIid)
}

func InvalidateMRDiffCache(repoInternalID int32, mrIid int32) {
	redislib.Client.Del(context.Background(), mrDiffCacheKey(repoInternalID, mrIid))
}

type MRDiffPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId"    validate:"required,uuid"`
	MrIid     int    `path:"mrIid"     validate:"required"`
}

type GetMergeRequestDiffEndpoint struct{}

func (GetMergeRequestDiffEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests/{mrIid}/diff"
}
func (GetMergeRequestDiffEndpoint) GetMethod() string  { return http.MethodGet }
func (GetMergeRequestDiffEndpoint) GetSummary() string { return "Get merge request diff files and raw diff" }

func (GetMergeRequestDiffEndpoint) Handle(
	req httplib.Request[MRDiffPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.MergeRequestDiffResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[schemas.MergeRequestDiffResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Merge request diffs are only supported for GitLab repositories"},
			Data:       pkg.Zero[schemas.MergeRequestDiffResponse](),
		}
	}

	iid := int32(req.PathParams.MrIid)
	cacheKey := mrDiffCacheKey(existing.InternalID, iid)

	if cached, err := redislib.Client.Get(req.Ctx, cacheKey).Bytes(); err == nil {
		var resp schemas.MergeRequestDiffResponse
		if json.Unmarshal(cached, &resp) == nil {
			return httplib.Response[schemas.MergeRequestDiffResponse]{
				StatusCode: http.StatusOK,
				Message:    httplib.ResponseMessage{Code: "success", Text: "Merge request diff fetched"},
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
				return httplib.ErrUnauthorized[schemas.MergeRequestDiffResponse]("gitlab-not-connected")
			}
			return httplib.ErrInternal[schemas.MergeRequestDiffResponse](err)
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

	files, err := s.FetchMergeRequestDiffFiles(existing.InternalID, iid)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrForbidden[schemas.MergeRequestDiffResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[schemas.MergeRequestDiffResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.MergeRequestDiffResponse](err)
	}

	rawDiff, err := s.FetchMergeRequestRawDiff(existing.InternalID, iid)
	if err != nil {
		return httplib.ErrInternal[schemas.MergeRequestDiffResponse](err)
	}

	fileResponses := make([]schemas.MergeRequestDiffFileResponse, 0, len(files))
	for _, f := range files {
		fileResponses = append(fileResponses, schemas.MergeRequestDiffFileResponse{
			OldPath:       f.OldPath,
			NewPath:       f.NewPath,
			NewFile:       f.NewFile,
			RenamedFile:   f.RenamedFile,
			DeletedFile:   f.DeletedFile,
			GeneratedFile: f.GeneratedFile,
			Collapsed:     f.Collapsed,
			TooLarge:      f.TooLarge,
			Diff:          f.Diff,
		})
	}

	resp := schemas.MergeRequestDiffResponse{
		Files:   fileResponses,
		RawDiff: rawDiff,
	}

	if b, err := json.Marshal(resp); err == nil {
		redislib.Client.Set(context.Background(), cacheKey, b, mrDiffCacheTTL)
	}

	return httplib.Response[schemas.MergeRequestDiffResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Merge request diff fetched"},
		Data:       resp,
	}
}
