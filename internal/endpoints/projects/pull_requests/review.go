package pull_requests

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/workerlib/ai_review_worker"
)

type TriggerAIReviewEndpoint struct{}

type TriggerAIReviewParams struct {
	OrgID     string `path:"orgId"`
	ProjectID string `path:"projectId"`
	PRID      string `path:"id"`
}

func (TriggerAIReviewEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/projects/{projectId}/pull-requests/{id}/review"
}
func (TriggerAIReviewEndpoint) GetMethod() string { return http.MethodPost }
func (TriggerAIReviewEndpoint) GetSummary() string {
	return "Trigger AI review for a pull request"
}

func (e TriggerAIReviewEndpoint) Handle(
	req httplib.Request[TriggerAIReviewParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	me := httplib.Resolve[db.User](req.Ctx)
	org := httplib.Resolve[db.Organization](req.Ctx)
	prID := req.PathParams.PRID
	loglib.Logger.Info().Str("pr_id", prID).Msg("Got request to trigger AI review for PR")
	if err := ai_review_worker.TriggerAIReview(req.Ctx, prID, me.ID.String(), org.ID.String()); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusAccepted}
}
