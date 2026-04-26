package reviews

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListPullRequestReviewsEndpoint struct{}

func (ListPullRequestReviewsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews"
}
func (ListPullRequestReviewsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListPullRequestReviewsEndpoint) GetSummary() string { return "List reviews for a pull request" }

func (ListPullRequestReviewsEndpoint) Handle(
	req httplib.Request[schemas.PRReviewPathParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.ListPRReviewsResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	prID, err := dblib.ParseUUID(req.PathParams.PrID)
	if err != nil {
		return httplib.ErrBadRequest[schemas.ListPRReviewsResponse]("invalid prId")
	}

	rows, err := dblib.Queries().GetPullRequestReviews(req.Ctx, prID)
	if err != nil {
		return httplib.ErrInternal[schemas.ListPRReviewsResponse](err)
	}

	published := make([]schemas.PublishedPRReviewResponse, 0, len(rows))
	for _, row := range rows {
		var dto dtos.PRReviewDTO
		if err := dto.Scan(row); err != nil {
			return httplib.ErrInternal[schemas.ListPRReviewsResponse](err)
		}
		comments := make([]schemas.PRReviewCommentResponse, 0, len(dto.Comments))
		for _, c := range dto.Comments {
			comments = append(comments, schemas.PRReviewCommentResponse{
				ID:        c.ID,
				File:      c.File,
				Line:      c.Line,
				Content:   c.Content,
				CreatedAt: c.CreatedAt,
			})
		}
		var author *schemas.TaskEventUserResponse
		if dto.Author != nil {
			author = &schemas.TaskEventUserResponse{
				ID:   dto.Author.ID,
				Name: dto.Author.Name,
			}
		}
		published = append(published, schemas.PublishedPRReviewResponse{
			ID:        dto.Review.ID,
			Author:    author,
			State:     dto.Review.State,
			CreatedAt: dto.Review.CreatedAt,
			Comments:  comments,
		})
	}

	draftRow, err := dblib.Queries().DraftPullRequestReview(req.Ctx, db.DraftPullRequestReviewParams{
		Pr:     prID,
		Author: me.ID,
	})

	var draft *schemas.DraftPRReviewResponse
	if err == nil {
		draftComments, err := dblib.Queries().GetDraftReviewComments(req.Ctx, draftRow.ID)
		if err != nil {
			return httplib.ErrInternal[schemas.ListPRReviewsResponse](err)
		}
		comments := make([]schemas.PRReviewCommentResponse, 0, len(draftComments))
		for _, c := range draftComments {
			comments = append(comments, schemas.PRReviewCommentResponse{
				ID:        c.ID.String(),
				File:      c.FilePath,
				Line:      c.Line,
				Content:   c.Comment,
				CreatedAt: c.CreatedAt.Time,
			})
		}
		draft = &schemas.DraftPRReviewResponse{
			ID:        draftRow.ID.String(),
			State:     string(draftRow.State),
			CreatedAt: draftRow.CreatedAt.Time,
			Comments:  comments,
		}
	} else if !dblib.NoRowsErr(err) {
		return httplib.ErrInternal[schemas.ListPRReviewsResponse](err)
	}

	return httplib.Response[schemas.ListPRReviewsResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Reviews retrieved"},
		Data: schemas.ListPRReviewsResponse{
			Published: published,
			Draft:     draft,
		},
	}
}
