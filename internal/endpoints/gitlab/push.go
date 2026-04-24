package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type WebhooksPushEndpoint struct{}

func (WebhooksPushEndpoint) GetPath() string   { return "/api/v1/gitlab/webhooks/push" }
func (WebhooksPushEndpoint) GetMethod() string { return http.MethodPost }
func (WebhooksPushEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for push events"
}

func (WebhooksPushEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.PushEventReqBody, schemas.GitlabEventReqHeaders],
) httplib.Response[pkg.None] {
	loglib.Logger.Info().
		Str("secret", req.Headers.Secret).
		Str("host", req.Headers.Host).
		RawJSON("body", fmt.Appendf(nil, "%v", req.Body)).
		Msg("Received push webhook")

	taskID := strings.TrimPrefix(strings.Split(strings.TrimPrefix(req.Body.Ref, "refs/heads/"), "]")[0], "[")
	taskUUID, err := dblib.ParseUUID(taskID)
	if err != nil {
		loglib.Logger.Warn().
			Str("ref", req.Body.Ref).
			Str("taskId", taskID).
			Msg("Failed to parse task ID from GitLab push webhook ref")
		return httplib.ErrUnprocessable[pkg.None]("Invalid task ID in ref")
	}

	repoCtx, err := dblib.Queries().RepositoryEventContext(req.Ctx, db.RepositoryEventContextParams{
		InternalID:  int32(req.Body.ProjectID),
		GithostType: db.GithostTypeGitlab,
		GithostUrl:  req.Headers.Host,
		SecretKey:   dblib.NullText(req.Headers.Secret),
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("secret", req.Headers.Secret).
				Str("host", req.Headers.Host).
				Msg("No matching repository found for push webhook")
			return httplib.ErrNotFound[pkg.None]("Repository not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query repository for push webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	totalCommits := len(req.Body.Commits)
	lastCommit := req.Body.Commits[totalCommits - 1]
	if err := dblib.Queries().CreateGitPushTaskEvent(req.Ctx, db.CreateGitPushTaskEventParams{
		Task:              taskUUID,
		Repository:        repoCtx.Repository.ID,
		LastCommit:        lastCommit.ID,
		LastCommitMessage: lastCommit.Message,
		TotalCommitsCount: dblib.NullInt4(int32(totalCommits)),
		GitUserID:         int32(req.Body.UserID),
		GitUserName:       dblib.NullText(req.Body.UserName),
		GitUserUsername:   req.Body.UserUsername,
		GitUserEmail:      dblib.NullText(req.Body.UserEmail),
		GitUserAvatarUrl:  dblib.NullText(req.Body.UserAvatar),
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to create task event for push webhook")
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
