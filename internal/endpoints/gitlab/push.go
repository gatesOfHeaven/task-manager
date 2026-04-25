package gitlab

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"task-manager/internal/db"
	repomrs "task-manager/internal/endpoints/projects/repositories/merge_requests"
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

	q := dblib.Queries()

	repoCtx, err := q.RepositoryEventContext(req.Ctx, db.RepositoryEventContextParams{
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

	branch := strings.TrimPrefix(req.Body.Ref, "refs/heads/")
	taskCodePattern := regexp.MustCompile(`(?:^|/)([A-Za-z0-9]+)-(\d+)/`)
	matches := taskCodePattern.FindStringSubmatch(branch + "/")
	if matches == nil {
		loglib.Logger.Warn().
			Str("ref", req.Body.Ref).
			Msg("Branch name does not match task code pattern")
		return httplib.ErrUnprocessable[pkg.None]("Branch name does not match task code pattern")
	}
	projectCode := matches[1]
	taskNumber, _ := strconv.Atoi(matches[2])

	taskUUID, err := q.GetTaskByProjectCodeAndNumber(req.Ctx, db.GetTaskByProjectCodeAndNumberParams{
		Code:       projectCode,
		TaskNumber: dblib.NullInt4(int32(taskNumber)),
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("ref", req.Body.Ref).
				Str("projectCode", projectCode).
				Int("taskNumber", taskNumber).
				Msg("No matching task found for branch name")
			return httplib.ErrNotFound[pkg.None]("Task not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query task for push webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	totalCommits := len(req.Body.Commits)
	lastCommit := req.Body.Commits[totalCommits-1]
	if err := q.CreateGitPushTaskEvent(req.Ctx, db.CreateGitPushTaskEventParams{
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
		Branch:            branch,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to create task event for push webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	// Invalidate diff and commits caches if this branch has an open MR — the changeset has changed.
	if pr, err := q.GetOpenPullRequestByRepositoryAndBranch(req.Ctx, db.GetOpenPullRequestByRepositoryAndBranchParams{
		Repository:   repoCtx.Repository.ID,
		SourceBranch: branch,
	}); err == nil {
		repomrs.InvalidateMRDiffCache(repoCtx.Repository.InternalID, pr.ExternalPrNumber)
		repomrs.InvalidateMRCommitsCache(repoCtx.Repository.InternalID, pr.ExternalPrNumber)
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
