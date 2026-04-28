package events

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type ListSprintTaskEventsEndpoint struct{}

func (ListSprintTaskEventsEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events"
}
func (ListSprintTaskEventsEndpoint) GetMethod() string  { return http.MethodGet }
func (ListSprintTaskEventsEndpoint) GetSummary() string { return "List events for a sprint task" }

func (ListSprintTaskEventsEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.TaskEventResponse] {
	task := httplib.Resolve[db.Task](req.Ctx)

	rows, err := dblib.Queries().GetTaskEventsByTask(req.Ctx, task.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.TaskEventResponse](err)
	}

	response := make([]schemas.TaskEventResponse, 0, len(rows))
	for _, row := range rows {
		var dto dtos.TaskEventDTO
		if err := dto.Scan(row); err != nil {
			return httplib.ErrInternal[[]schemas.TaskEventResponse](err)
		}
		response = append(response, toTaskEventResponse(dto))
	}

	return httplib.Response[[]schemas.TaskEventResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Events retrieved"},
		Data:       response,
	}
}

func toTaskEventResponse(dto dtos.TaskEventDTO) schemas.TaskEventResponse {
	r := schemas.TaskEventResponse{
		ID:        dto.Event.ID,
		Type:      dto.Event.Type,
		CreatedAt: dto.Event.CreatedAt,
	}

	if dto.Comment != nil {
		comment := &schemas.TaskEventCommentResponse{
			ID:        dto.Comment.ID,
			Content:   dto.Comment.Content,
			CreatedAt: dto.Comment.CreatedAt,
		}
		if dto.CommentUser != nil {
			comment.User = &schemas.TaskEventUserResponse{
				ID:   dto.CommentUser.ID,
				Name: dto.CommentUser.Name,
			}
		}
		changes := make([]schemas.TaskEventCommentChangeResponse, len(dto.CommentChanges))
		for i, c := range dto.CommentChanges {
			changes[i] = schemas.TaskEventCommentChangeResponse{
				ID:        c.ID,
				Field:     string(c.Field),
				OldValue:  pkg.Unptr(c.OldValue),
				NewValue:  pkg.Unptr(c.NewValue),
				CreatedAt: c.CreatedAt,
			}
		}
		comment.Changes = changes
		r.Comment = comment
	}

	if dto.GitPush != nil {
		r.GitPush = &schemas.TaskEventGitPushResponse{
			Repository:        dto.GitPush.Repository,
			LastCommit:        dto.GitPush.LastCommit,
			LastCommitMessage: dto.GitPush.LastCommitMessage,
			TotalCommitsCount: *dto.GitPush.TotalCommitsCount,
			Branch:            dto.GitPush.Branch,
			GitUserName:       *dto.GitPush.GitUserName,
			GitUserUsername:   dto.GitPush.GitUserUsername,
			GitUserEmail:      dto.GitPush.GitUserEmail,
			GitUserAvatarUrl:  *dto.GitPush.GitUserAvatarUrl,
		}
	}

	if dto.PullRequest != nil {
		pr := &schemas.TaskEventPRResponse{
			ID:               dto.PullRequest.ID,
			Name:             dto.PullRequest.Name,
			State:            dto.PullRequest.State,
			SourceBranch:     dto.PullRequest.SourceBranch,
			TargetBranch:     dto.PullRequest.TargetBranch,
			ExternalPrNumber: dto.PullRequest.ExternalPrNumber,
		}
		if dto.PRAuthor != nil {
			pr.Author = &schemas.TaskEventUserResponse{
				ID:   dto.PRAuthor.ID,
				Name: dto.PRAuthor.Name,
			}
		}
		r.PR = pr
	}

	if dto.PRReview != nil {
		summary := ""
		if dto.PRReview.Summary != nil {
			summary = *dto.PRReview.Summary
		}
		review := &schemas.TaskEventPRReviewResponse{
			State:   dto.PRReview.State,
			Summary: summary,
		}
		if dto.ReviewAuthor != nil {
			review.Author = &schemas.TaskEventUserResponse{
				ID:   dto.ReviewAuthor.ID,
				Name: dto.ReviewAuthor.Name,
			}
		}
		r.PRReview = review
	}

	if dto.PRFinish != nil {
		finish := &schemas.TaskEventPRFinishResponse{
			State: dto.PRFinish.State,
		}
		if dto.FinishInitiator != nil {
			finish.Initiator = &schemas.TaskEventUserResponse{
				ID:   dto.FinishInitiator.ID,
				Name: dto.FinishInitiator.Name,
			}
		}
		r.PRFinish = finish
	}

	return r
}
