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

const mrListCacheTTL = 5 * time.Minute

func mrListCacheKey(repoInternalID int32, params schemas.ListMergeRequestsQuery) string {
	return fmt.Sprintf("mr_list:%d:%s:%s:%s:%s:%s",
		repoInternalID,
		params.State,
		params.IIDs,
		params.Milestone,
		params.Labels,
		params.MyReactionEmoji,
	)
}

func InvalidateMRListCache(repoInternalID int32) {
	ctx := context.Background()
	pattern := fmt.Sprintf("mr_list:%d:*", repoInternalID)
	var cursor uint64
	for {
		keys, nextCursor, err := redislib.Client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			break
		}
		if len(keys) > 0 {
			redislib.Client.Del(ctx, keys...)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
}

type ListMergeRequestsEndpoint struct{}

func (ListMergeRequestsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests"
}
func (ListMergeRequestsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListMergeRequestsEndpoint) GetSummary() string { return "List GitLab merge requests for a repository" }

func (ListMergeRequestsEndpoint) Handle(
	req httplib.Request[pkg.None, schemas.ListMergeRequestsQuery, pkg.None, pkg.None],
) httplib.Response[[]schemas.MergeRequestResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)
	me := httplib.Resolve[db.User](req.Ctx)

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[[]schemas.MergeRequestResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Merge requests are only supported for GitLab repositories"},
		}
	}

	cacheKey := mrListCacheKey(existing.InternalID, req.QueryParams)
	if cached, err := redislib.Client.Get(req.Ctx, cacheKey).Bytes(); err == nil {
		var resp []schemas.MergeRequestResponse
		if json.Unmarshal(cached, &resp) == nil {
			return httplib.Response[[]schemas.MergeRequestResponse]{
				StatusCode: http.StatusOK,
				Message:    httplib.ResponseMessage{Code: "success", Text: "Merge requests fetched"},
				Data:       resp,
			}
		}
	}

	var s gitlab.GitLabService
	isOAuth := !existing.SecretKey.Valid

	if isOAuth {
		account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
			UserID:   me.ID,
			Provider: "gitlab",
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrUnauthorized[[]schemas.MergeRequestResponse]("gitlab-not-connected")
			}
			return httplib.ErrInternal[[]schemas.MergeRequestResponse](err)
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

	params := gitlab.MRListParams{
		State:           req.QueryParams.State,
		IIDs:            req.QueryParams.IIDs,
		Milestone:       req.QueryParams.Milestone,
		Labels:          req.QueryParams.Labels,
		MyReactionEmoji: req.QueryParams.MyReactionEmoji,
	}

	mrs, err := s.FetchMergeRequests(existing.InternalID, params)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			return httplib.ErrForbidden[[]schemas.MergeRequestResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[[]schemas.MergeRequestResponse](err.Error())
		}
		return httplib.ErrInternal[[]schemas.MergeRequestResponse](err)
	}

	// Ensure every MR has a pull_request record in our DB so prId is always populated.
	// ON CONFLICT DO NOTHING means existing records are left untouched.
	for _, mr := range mrs {
		name := fmt.Sprintf("#%d %s -> %s", mr.IID, mr.SourceBranch, mr.TargetBranch)
		_ = dblib.Queries().CreatePullRequestWithoutTask(req.Ctx, db.CreatePullRequestWithoutTaskParams{
			Repository:       existing.ID,
			ExternalPrNumber: mr.IID,
			Author:           me.ID,
			Name:             name,
			State:            mr.State,
			SourceBranch:     mr.SourceBranch,
			TargetBranch:     mr.TargetBranch,
		})
	}

	iids := make([]int32, 0, len(mrs))
	for _, mr := range mrs {
		iids = append(iids, mr.IID)
	}
	prByIID := make(map[int32]string)
	if len(iids) > 0 {
		prs, err := dblib.Queries().GetPullRequestsByRepositoryAndNumbers(req.Ctx, db.GetPullRequestsByRepositoryAndNumbersParams{
			Repository: existing.ID,
			Column2:    iids,
		})
		if err == nil {
			for _, pr := range prs {
				prByIID[pr.ExternalPrNumber] = pr.ID.String()
			}
		}
	}

	result := make([]schemas.MergeRequestResponse, 0, len(mrs))
	for _, mr := range mrs {
		assignees := make([]schemas.MRAuthor, 0, len(mr.Assignees))
		for _, a := range mr.Assignees {
			assignees = append(assignees, schemas.MRAuthor{Name: a.Name, Username: a.Username})
		}
		milestone := ""
		if mr.Milestone != nil {
			milestone = mr.Milestone.Title
		}
		result = append(result, schemas.MergeRequestResponse{
			IID:          mr.IID,
			ProjectID:    mr.ProjectID,
			Title:        mr.Title,
			State:        mr.State,
			Draft:        mr.Draft,
			WebURL:       mr.WebURL,
			SourceBranch: mr.SourceBranch,
			TargetBranch: mr.TargetBranch,
			Author:       schemas.MRAuthor{Name: mr.Author.Name, Username: mr.Author.Username},
			Assignees:    assignees,
			Labels:       mr.Labels,
			Milestone:    milestone,
			CreatedAt:    mr.CreatedAt,
			UpdatedAt:    mr.UpdatedAt,
			MergedAt:     mr.MergedAt,
			PrID:         prByIID[mr.IID],
		})
	}

	if b, err := json.Marshal(result); err == nil {
		redislib.Client.Set(context.Background(), cacheKey, b, mrListCacheTTL)
	}

	return httplib.Response[[]schemas.MergeRequestResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Merge requests fetched"},
		Data:       result,
	}
}
