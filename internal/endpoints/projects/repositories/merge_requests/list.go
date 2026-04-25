package merge_requests

import (
	"errors"
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/integrations/gitlab"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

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

	if existing.GithostType != db.GithostTypeGitlab {
		return httplib.Response[[]schemas.MergeRequestResponse]{
			StatusCode: http.StatusNotImplemented,
			Message:    httplib.ResponseMessage{Code: "not-implemented", Text: "Merge requests are only supported for GitLab repositories"},
			Data:       pkg.Zero[[]schemas.MergeRequestResponse](),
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

	// batch-look up which MRs have a pull_request record in our DB
	iids := make([]int32, 0, len(mrs))
	for _, mr := range mrs {
		iids = append(iids, mr.IID)
	}
	prByIID := map[int32]pgtype.UUID{}
	if len(iids) > 0 {
		prs, err := dblib.Queries().GetPullRequestsByRepositoryAndNumbers(req.Ctx, db.GetPullRequestsByRepositoryAndNumbersParams{
			Repository: existing.ID,
			Column2:    iids,
		})
		if err == nil {
			for _, pr := range prs {
				prByIID[pr.ExternalPrNumber] = pr.ID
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
		var prID *string
		if id, ok := prByIID[mr.IID]; ok {
			s := id.String()
			prID = &s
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
			PrID:         prID,
		})
	}

	return httplib.Response[[]schemas.MergeRequestResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Merge requests fetched"},
		Data:       result,
	}
}
