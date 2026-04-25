package repositories

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/valyala/fasthttp"
)

type SyncRepositoryEndpoint struct{}

func (SyncRepositoryEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/sync"
}
func (SyncRepositoryEndpoint) GetMethod() string  { return http.MethodPost }
func (SyncRepositoryEndpoint) GetSummary() string { return "Sync repository info from git host" }

func (SyncRepositoryEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.RepositoryResponse] {
	existing := httplib.Resolve[db.Repository](req.Ctx)

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[schemas.RepositoryResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Sync is only supported for GitLab repositories"},
			Data:       pkg.Zero[schemas.RepositoryResponse](),
		}
	}

	params := db.UpdateRepositoryParams{
		ID:              existing.ID,
		GithostType:     existing.GithostType,
		GithostUrl:      existing.GithostUrl,
		InternalID:      existing.InternalID,
		Name:            existing.Name,
		SecretKey:       existing.SecretKey,
		SecretExpiresAt: existing.SecretExpiresAt,
		DefaultBranch:   existing.DefaultBranch,
	}

	me := httplib.Resolve[db.User](req.Ctx)

	var s gitlab.GitLabService
	isOAuth := !existing.SecretKey.Valid

	if isOAuth {
		account, err := dblib.Queries().GetOAuthAccountByUserAndProvider(req.Ctx, db.GetOAuthAccountByUserAndProviderParams{
			UserID:   me.ID,
			Provider: "gitlab",
		})
		if err != nil {
			if dblib.NoRowsErr(err) {
				return httplib.ErrUnauthorized[schemas.RepositoryResponse]("gitlab-not-connected")
			}
			return httplib.ErrInternal[schemas.RepositoryResponse](err)
		}
		s = gitlab.GitLabService{
			BaseUrl:    existing.GithostUrl,
			OAuthToken: account.AccessToken,
			RepoId:     existing.InternalID,
		}
	} else {
		s = gitlab.GitLabService{
			BaseUrl:      existing.GithostUrl,
			PrivateToken: existing.SecretKey.String,
			RepoId:       existing.InternalID,
		}
	}

	repoInfo, err := s.FetchRepoInfoByID(existing.InternalID)
	if err != nil {
		if errors.As(err, &gitlab.InvalidPrivateTokenError{}) {
			if !isOAuth {
				params.SecretExpiresAt = pgtype.Timestamptz{Time: time.Unix(0, 0), Valid: true}
				_, _ = dblib.Queries().UpdateRepository(req.Ctx, params)
			}
			return httplib.ErrForbidden[schemas.RepositoryResponse](err.Error())
		}
		if errors.As(err, &gitlab.ProjectNotFoundError{}) {
			return httplib.ErrNotFound[schemas.RepositoryResponse](err.Error())
		}
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	params.Name = repoInfo.NameWithNamespace
	params.DefaultBranch = dblib.NullText(repoInfo.DefaultBranch)
	repository, err := dblib.Queries().UpdateRepository(req.Ctx, params)
	if err != nil {
		return httplib.ErrInternal[schemas.RepositoryResponse](err)
	}

	syncMergeRequests(req.Ctx, s, existing, me.ID, dblib.Queries())

	return httplib.Response[schemas.RepositoryResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Repository synced"},
		Data:       toRepositoryResponse(repository),
	}
}

func syncMergeRequests(ctx *fasthttp.RequestCtx, s gitlab.GitLabService, repo db.Repository, authorID pgtype.UUID, q *db.Queries) {
	mrs, err := s.FetchMergeRequests(repo.InternalID, gitlab.MRListParams{})
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("sync: failed to fetch merge requests from GitLab")
		return
	}

	iids := make([]int32, 0, len(mrs))
	for _, mr := range mrs {
		iids = append(iids, mr.IID)
	}

	existing, err := q.GetPullRequestsByRepositoryAndNumbers(ctx, db.GetPullRequestsByRepositoryAndNumbersParams{
		Repository: repo.ID,
		Column2:    iids,
	})
	if err != nil {
		loglib.Logger.Warn().Err(err).Msg("sync: failed to query existing pull requests")
		return
	}
	existingIIDs := make(map[int32]struct{}, len(existing))
	for _, pr := range existing {
		existingIIDs[pr.ExternalPrNumber] = struct{}{}
	}

	taskCodePattern := regexp.MustCompile(`(?:^|/)([A-Za-z0-9]+)-(\d+)/`)

	for _, mr := range mrs {
		if _, ok := existingIIDs[mr.IID]; ok {
			continue
		}

		var taskID pgtype.UUID
		matches := taskCodePattern.FindStringSubmatch(mr.SourceBranch + "/")
		if matches != nil {
			projectCode := matches[1]
			taskNumber, _ := strconv.Atoi(matches[2])
			id, err := q.GetTaskByProjectCodeAndNumber(ctx, db.GetTaskByProjectCodeAndNumberParams{
				Code:       projectCode,
				TaskNumber: dblib.NullInt4(int32(taskNumber)),
			})
			if err != nil && !dblib.NoRowsErr(err) {
				loglib.Logger.Warn().Err(err).Str("branch", mr.SourceBranch).Msg("sync: failed to look up task for MR")
			}
			taskID = id
		}

		if taskID.Valid {
			if err := q.CreatePullRequest(ctx, db.CreatePullRequestParams{
				Task:             taskID,
				Repository:       repo.ID,
				ExternalPrNumber: mr.IID,
				Author:           authorID,
				Name:             mr.Title,
				State:            mr.State,
				SourceBranch:     mr.SourceBranch,
				TargetBranch:     mr.TargetBranch,
			}); err != nil {
				loglib.Logger.Warn().Err(err).Int32("iid", mr.IID).Msg("sync: failed to create pull request with task")
			}
		} else {
			if err := q.CreatePullRequestWithoutTask(ctx, db.CreatePullRequestWithoutTaskParams{
				Repository:       repo.ID,
				ExternalPrNumber: mr.IID,
				Author:           authorID,
				Name:             mr.Title,
				State:            mr.State,
				SourceBranch:     mr.SourceBranch,
				TargetBranch:     mr.TargetBranch,
			}); err != nil {
				loglib.Logger.Warn().Err(err).Int32("iid", mr.IID).Msg("sync: failed to create pull request without task")
			}
		}
	}
}
