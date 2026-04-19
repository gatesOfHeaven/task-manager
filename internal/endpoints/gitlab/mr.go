package gitlab

import (
	"fmt"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type WebhooksMergeRequestEndpoint struct{}

func (WebhooksMergeRequestEndpoint) GetPath()    string { return "/api/v1/gitlab/webhooks/merge-request" }
func (WebhooksMergeRequestEndpoint) GetMethod()  string { return http.MethodPost }
func (WebhooksMergeRequestEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for merge request events"
}

func (WebhooksMergeRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, schemas.GitlabEventReqHeaders],
) httplib.Response[pkg.None] {
	loglib.Logger.Info().
		Str("secret", req.Headers.Secret).
		Str("host", req.Headers.Host).
		RawJSON("body", []byte(fmt.Sprintf("%v", req.Body))).
		Msg("Received merge request webhook")
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Merge request webhook received successfully",
		},
		Data: pkg.None{},
	}
}
