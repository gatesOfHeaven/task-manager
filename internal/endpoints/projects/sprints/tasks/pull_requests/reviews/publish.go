package reviews

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type PublishPullRequestReviewEndpoint struct{}

func (PublishPullRequestReviewEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews"
}
func (PublishPullRequestReviewEndpoint) GetMethod() string  { return http.MethodPut }
func (PublishPullRequestReviewEndpoint) GetSummary() string { return "Publish the current user's draft review" }

func (PublishPullRequestReviewEndpoint) Handle(
	req httplib.Request[schemas.PRReviewPathParams, pkg.None, schemas.PublishDraftReviewBody, pkg.None],
) httplib.Response[pkg.None] {
	me := httplib.Resolve[db.User](req.Ctx)
	task := httplib.Resolve[db.Task](req.Ctx)

	prID, err := dblib.ParseUUID(req.PathParams.PrID)
	if err != nil {
		return httplib.ErrBadRequest[pkg.None]("invalid prId")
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

	_, err = dblib.Transaction(req.Ctx, "publish_draft_review", func(q *db.Queries) (pkg.None, error) {
		eventID, err := q.CreateTaskEvent(req.Ctx, db.CreateTaskEventParams{
			Task: task.ID,
			Type: db.TaskEventTypePrReview,
		})
		if err != nil {
			return pkg.None{}, err
		}

		return pkg.None{}, q.PublishDraftReview(req.Ctx, db.PublishDraftReviewParams{
			ID:      draft.ID,
			State:   db.PrReviewState(req.Body.State),
			Summary: pgtype.Text{String: req.Body.Summary, Valid: req.Body.Summary != ""},
			Event:   eventID,
		})
	})
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusAccepted,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Review published"},
	}
}
