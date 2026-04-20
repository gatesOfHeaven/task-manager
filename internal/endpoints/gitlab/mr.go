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

	prID := strings.TrimPrefix(strings.Split(req.Body.ObjectAttributes.Title, "]")[0], "[")
	prUUID, err := dblib.ParseUUID(prID)
	if err != nil {
		loglib.Logger.Warn().
			Str("prId", prID).
			Str("prTitle", req.Body.ObjectAttributes.Title).
			Msg("Failed to parse pull request ID from GitLab merge request webhook title")
		return httplib.ErrUnprocessable[pkg.None]("Invalid pull request ID in title")
	}
	q := dblib.Queries()
	prCtx, err := q.PullRequestEventContext(req.Ctx, prUUID)
	if err != nil {
		if dblib.NoRowsErr(err) {
			loglib.Logger.Info().
				Str("prId", prID).
				Str("prTitle", req.Body.ObjectAttributes.Title).
				Msg("Pull request was created outside of StackView system")
			return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
		}
		loglib.Logger.Error().Err(err).
			Str("prId", prID).
			Str("prTitle", req.Body.ObjectAttributes.Title).
			Msg("Failed to query pull request for merge request webhook")
		return httplib.ErrInternal[pkg.None](err)
	}

	switch req.Body.ObjectAttributes.Action {
	case "approval", "unapproval":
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
			loglib.Logger.Error().Err(err).
				Str("prId", prID).
				Str("prTitle", req.Body.ObjectAttributes.Title).
				Msg("Failed to query user for merge request webhook")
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
			loglib.Logger.Error().Err(err).
				Str("prId", prID).
				Str("prTitle", req.Body.ObjectAttributes.Title).
				Msg("Failed to review pull request for merge request webhook")
			return httplib.ErrInternal[pkg.None](err)
		}
	default:
		loglib.Logger.Info().
			Str("action", req.Body.ObjectAttributes.Action).
			Msg("Pull request event received with unsupported action, attempting to create pull request if it doesn't exist")
	}
	return httplib.Response[pkg.None]{StatusCode: http.StatusNoContent}
}