package reviews

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type DeletePullRequestReviewCommentEndpoint struct{}

func (DeletePullRequestReviewCommentEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews/comments/{commentId}"
}
func (DeletePullRequestReviewCommentEndpoint) GetMethod() string { return http.MethodDelete }
func (DeletePullRequestReviewCommentEndpoint) GetSummary() string {
	return "Delete a comment from the current user's draft review"
}

func (DeletePullRequestReviewCommentEndpoint) Handle(
	req httplib.Request[schemas.PRReviewCommentPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	me := httplib.Resolve[db.User](req.Ctx)

	prID, err := dblib.ParseUUID(req.PathParams.PrID)
	if err != nil {
		return httplib.ErrBadRequest[pkg.None]("invalid prId")
	}

	commentID, err := dblib.ParseUUID(req.PathParams.CommentID)
	if err != nil {
		return httplib.ErrBadRequest[pkg.None]("invalid commentId")
	}

	draft, err := dblib.Queries().DraftPullRequestReview(req.Ctx, db.DraftPullRequestReviewParams{
		Pr:     prID,
		Author: me.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			return httplib.ErrNotFound[pkg.None]("no draft review found")
		}
		return httplib.ErrInternal[pkg.None](err)
	}

	if err := dblib.Queries().DeleteDraftReviewComment(req.Ctx, db.DeleteDraftReviewCommentParams{
		ID:       commentID,
		PrReview: draft.ID,
	}); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusNoContent,
	}
}
