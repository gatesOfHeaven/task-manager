package gitlab

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"task-manager/internal/db"
	repomrs "task-manager/internal/endpoints/projects/repositories/merge_requests"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type WebhooksMergeRequestEndpoint struct{}

func (WebhooksMergeRequestEndpoint) GetPath() string   { return "/api/v1/gitlab/webhooks/merge-request" }
func (WebhooksMergeRequestEndpoint) GetMethod() string { return http.MethodPost }
func (WebhooksMergeRequestEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for merge request events"
}

func (e WebhooksMergeRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
) httplib.Response[pkg.None] {
	loglib.Logger.Info().
		Str("secret", req.Headers.Secret).
		Str("host", req.Headers.Host).
		RawJSON("body", fmt.Appendf(nil, "%v", req.Body)).
		Msg("Received merge request webhook")

	q := dblib.Queries()

	switch req.Body.ObjectAttributes.Action {
	case "open":
		return handleMROpen(req, q)
	case "close", "merge":
		return handleMRClose(req, q)
	case "approval", "unapproval":
		return handleMRReview(req, q)
	default:
		loglib.Logger.Info().
			Str("action", req.Body.ObjectAttributes.Action).
			Msg("Pull request event received with unsupported action")
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}

func handleMROpen(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
	q *db.Queries,
) httplib.Response[pkg.None] {
	branch := req.Body.ObjectAttributes.SourceBranch

	taskCodePattern := regexp.MustCompile(`(?:^|/)([A-Za-z0-9]+)-(\d+)/`)
	matches := taskCodePattern.FindStringSubmatch(branch + "/")
	if matches == nil {
		loglib.Logger.Warn().
			Str("branch", branch).
			Msg("MR source branch does not match task code pattern")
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
				Str("branch", branch).
				Str("projectCode", projectCode).
				Int("taskNumber", taskNumber).
				Msg("No matching task found for MR source branch")
			return httplib.ErrNotFound[pkg.None]("Task not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query task for merge request webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	repoCtx, err := q.RepositoryEventContext(req.Ctx, db.RepositoryEventContextParams{
		InternalID:  int32(req.Body.ObjectAttributes.SourceProjectID),
		GithostType: db.GithostTypeGitlab,
		GithostUrl:  req.Headers.Host,
		SecretKey:   dblib.NullText(req.Headers.Secret),
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("host", req.Headers.Host).
				Int("sourceProjectId", req.Body.ObjectAttributes.SourceProjectID).
				Msg("No matching repository found for merge request webhook")
			return httplib.ErrNotFound[pkg.None]("Repository not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query repository for merge request webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	author, err := q.GetUserWithProjectMembershipByEmail(req.Ctx, db.GetUserWithProjectMembershipByEmailParams{
		Email: req.Body.User.Email,
		ID:    repoCtx.Project.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("email", req.Body.User.Email).
				Str("projectId", repoCtx.Project.ID.String()).
				Msg("No matching user found for email in merge request open webhook")
			return httplib.ErrNotFound[pkg.None]("User not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query user for merge request open webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	iid := int32(req.Body.ObjectAttributes.IID)
	name := fmt.Sprintf("#%d %s -> %s", iid, branch, req.Body.ObjectAttributes.TargetBranch)

	err = q.CreatePullRequest(req.Ctx, db.CreatePullRequestParams{
		Task:             taskUUID,
		Repository:       repoCtx.Repository.ID,
		ExternalPrNumber: iid,
		Author:           author.User.ID,
		Name:             name,
		State:            req.Body.ObjectAttributes.State,
		SourceBranch:     branch,
		TargetBranch:     req.Body.ObjectAttributes.TargetBranch,
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to create pull request for merge request open webhook")
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}

// lookupPRContext resolves the repository by target project ID and looks up the PR by IID.
// Returns (prCtx, notFound, errResponse) — when notFound is true the PR doesn't exist in our
// system and the caller should return errResponse (204 No Content) immediately.
func lookupPRContext(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
	q *db.Queries,
) (db.PullRequestEventContextRow, bool, httplib.Response[pkg.None]) {
	repoCtx, err := q.RepositoryEventContext(req.Ctx, db.RepositoryEventContextParams{
		InternalID:  int32(req.Body.ObjectAttributes.TargetProjectID),
		GithostType: db.GithostTypeGitlab,
		GithostUrl:  req.Headers.Host,
		SecretKey:   dblib.NullText(req.Headers.Secret),
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("host", req.Headers.Host).
				Int("targetProjectId", req.Body.ObjectAttributes.TargetProjectID).
				Msg("No matching repository found for merge request webhook")
			return db.PullRequestEventContextRow{}, false, httplib.ErrNotFound[pkg.None]("Repository not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query repository for merge request webhook")
		return db.PullRequestEventContextRow{}, false, httplib.ErrInternal[pkg.None](err)
	}

	pr, err := q.GetPullRequestByRepositoryAndNumber(req.Ctx, db.GetPullRequestByRepositoryAndNumberParams{
		Repository:       repoCtx.Repository.ID,
		ExternalPrNumber: int32(req.Body.ObjectAttributes.IID),
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Info().
				Int("iid", req.Body.ObjectAttributes.IID).
				Msg("Pull request was created outside of StackView system")
			return db.PullRequestEventContextRow{}, true, httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query pull request for merge request webhook")
		return db.PullRequestEventContextRow{}, false, httplib.ErrInternal[pkg.None](err)
	}

	prCtx, err := q.PullRequestEventContext(req.Ctx, pr.ID)
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to load pull request event context for merge request webhook")
		return db.PullRequestEventContextRow{}, false, httplib.ErrInternal[pkg.None](err)
	}

	return prCtx, false, httplib.Response[pkg.None]{}
}

func handleMRClose(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
	q *db.Queries,
) httplib.Response[pkg.None] {
	prCtx, skip, errResp := lookupPRContext(req, q)
	if skip || errResp.StatusCode != 0 {
		return errResp
	}

	if err := q.UpdatePullRequestState(req.Ctx, db.UpdatePullRequestStateParams{
		ID:    prCtx.PullRequest.ID,
		State: req.Body.ObjectAttributes.State,
	}); err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to update pull request state for merge request close webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	repomrs.InvalidateMRDiffCache(prCtx.Repository.InternalID, prCtx.PullRequest.ExternalPrNumber)

	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}

func handleMRReview(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
	q *db.Queries,
) httplib.Response[pkg.None] {
	prCtx, skip, errResp := lookupPRContext(req, q)
	if skip || errResp.StatusCode != 0 {
		return errResp
	}

	loglib.Logger.Info().
		Str("action", req.Body.ObjectAttributes.Action).
		Str("user", req.Body.User.Username).
		Str("userEmail", req.Body.User.Email).
		Msg("Pull request decided by user")

	author, err := q.GetUserWithProjectMembershipByEmail(req.Ctx, db.GetUserWithProjectMembershipByEmailParams{
		Email: req.Body.User.Email,
		ID:    prCtx.Project.ID,
	})
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Warn().
				Str("email", req.Body.User.Email).
				Str("projectId", prCtx.Project.ID.String()).
				Msg("No matching user found for email in merge request webhook")
			return httplib.ErrNotFound[pkg.None]("User not found")
		}
		loglib.Logger.Error().Err(err).Msg("Failed to query user for merge request webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	state := db.PrReviewStateApproved
	if req.Body.ObjectAttributes.Action == "unapproval" {
		state = db.PrReviewStateChangesRequested
	}

	err = q.ReviewPullRequest(req.Ctx, db.ReviewPullRequestParams{
		Task:       prCtx.Task.ID,
		Author:     author.User.ID,
		AuthorType: db.PrReviewAuthorTypeHuman,
		State:      state,
		Summary:    dblib.NullText(fmt.Sprintf("Pull request %s by %s", state, author.User.Name)),
	})
	if err != nil {
		loglib.Logger.Error().Err(err).Msg("Failed to review pull request for merge request webhook")
		return httplib.ErrInternal[pkg.None](err)
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}
