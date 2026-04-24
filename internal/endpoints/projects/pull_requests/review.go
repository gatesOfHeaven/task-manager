package pull_requests

import (
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/workerlib/ai_review_worker"

	"github.com/jackc/pgx/v5/pgtype"
)

type TriggerAIReviewEndpoint struct{}

type TriggerAIReviewParams struct {
	PRID pgtype.UUID `path:"id"`
}

func (TriggerAIReviewEndpoint) GetPath() string {
	return "/api/v1/projects/{project}/pull-requests/{id}/review"
}
func (TriggerAIReviewEndpoint) GetMethod() string { return http.MethodPost }
func (TriggerAIReviewEndpoint) GetSummary() string {
	return "Trigger AI review for a pull request"
}

func (e TriggerAIReviewEndpoint) Handle(
	req httplib.Request[TriggerAIReviewParams, pkg.None, pkg.None, pkg.None],
) httplib.Response[pkg.None] {
	prID := req.PathParams.PRID.String()
	if err := ai_review_worker.TriggerAIReview(req.Ctx, prID); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{StatusCode: http.StatusAccepted}
}
