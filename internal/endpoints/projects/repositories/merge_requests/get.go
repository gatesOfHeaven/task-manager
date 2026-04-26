package merge_requests

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type GetMRPathParams struct {
	OrgID     string `path:"orgId"     validate:"required,uuid"`
	ProjectID string `path:"projectId" validate:"required,uuid"`
	RepoID    string `path:"repoId"    validate:"required,uuid"`
	MrID      string `path:"mrId"      validate:"required,uuid"`
}

type GetMergeRequestEndpoint struct{}

func (GetMergeRequestEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests/{mrId}"
}

func (GetMergeRequestEndpoint) GetMethod() string { return http.MethodGet }
func (GetMergeRequestEndpoint) GetSummary() string {
	return "Get details of a GitLab merge request for a repository"
}

func (GetMergeRequestEndpoint) Handle(
	req httplib.Request[GetMRPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.PullRequestInfoResponse] {
	mrID, err := dblib.ParseUUID(req.PathParams.MrID)
	if err != nil {
		return httplib.ErrUnprocessable[schemas.PullRequestInfoResponse]("Invalid merge request ID")
	}

	row, err := dblib.Queries().GetPullRequestInfoByID(req.Ctx, mrID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[schemas.PullRequestInfoResponse]("Merge request not found")
		}
		return httplib.ErrInternal[schemas.PullRequestInfoResponse](err)
	}

	if row.PullRequest.Repository != httplib.Resolve[db.Repository](req.Ctx).ID {
		return httplib.ErrNotFound[schemas.PullRequestInfoResponse]("Merge request not found")
	}

	resp := schemas.PullRequestInfoResponse{
		ID:               row.PullRequest.ID,
		ExternalPrNumber: row.PullRequest.ExternalPrNumber,
		Name:             row.PullRequest.Name,
		State:            row.PullRequest.State,
		SourceBranch:     row.PullRequest.SourceBranch,
		TargetBranch:     row.PullRequest.TargetBranch,
		CreatedAt:        row.PullRequest.CreatedAt,
		UpdatedAt:        row.PullRequest.UpdatedAt,
		Author:           schemas.MRAuthor{Name: row.User.Name, Username: row.User.Email},
		Repository: struct {
			ID   pgtype.UUID `json:"id"`
			Name string      `json:"name"`
		}{
			ID:   row.Repository.ID,
			Name: row.Repository.Name,
		},
	}

	if row.TaskID.Valid {
		resp.Task = &struct {
			ID    pgtype.UUID `json:"id"`
			Title string      `json:"title"`
		}{
			ID:    row.TaskID,
			Title: row.TaskTitle.String,
		}
	}

	if row.SprintID.Valid {
		resp.Sprint = &struct {
			ID   pgtype.UUID `json:"id"`
			Name string      `json:"name"`
		}{
			ID:   row.SprintID,
			Name: row.SprintName.String,
		}
	}

	return httplib.Response[schemas.PullRequestInfoResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Merge request retrieved"},
		Data:       resp,
	}
}
