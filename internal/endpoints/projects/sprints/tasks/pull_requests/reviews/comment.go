package reviews

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type CreatePullRequestReviewCommentEndpoint struct{}

func (CreatePullRequestReviewCommentEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews"
}
func (CreatePullRequestReviewCommentEndpoint) GetMethod() string { return http.MethodPost }
func (CreatePullRequestReviewCommentEndpoint) GetSummary() string {
	return "Add a comment to the current user's draft review"
}

func (CreatePullRequestReviewCommentEndpoint) Handle(
	req httplib.Request[schemas.PRReviewPathParams, pkg.None, schemas.CreateDraftReviewCommentBody, pkg.None],
) httplib.Response[schemas.CreateDraftReviewCommentResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	prID, err := dblib.ParseUUID(req.PathParams.PrID)
	if err != nil {
		return httplib.ErrBadRequest[schemas.CreateDraftReviewCommentResponse]("invalid prId")
	}

	draft, err := dblib.Queries().DraftPullRequestReview(req.Ctx, db.DraftPullRequestReviewParams{
		Pr:     prID,
		Author: me.ID,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.CreateDraftReviewCommentResponse](err)
	}

	comment, err := dblib.Queries().CreateDraftReviewComment(req.Ctx, db.CreateDraftReviewCommentParams{
		PrReview: draft.ID,
		FilePath: req.Body.File,
		Line:     req.Body.Line,
		Comment:  req.Body.Comment,
	})
	if err != nil {
		return httplib.ErrInternal[schemas.CreateDraftReviewCommentResponse](err)
	}

	return httplib.Response[schemas.CreateDraftReviewCommentResponse]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Comment added to draft review"},
		Data: schemas.CreateDraftReviewCommentResponse{
			ID:        comment.ID.String(),
			File:      comment.FilePath,
			Line:      comment.Line,
			Content:   comment.Comment,
			CreatedAt: comment.CreatedAt.Time,
		},
	}
}
