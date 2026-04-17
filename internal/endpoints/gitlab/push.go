package gitlab

import (
	"fmt"
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
)

type WebhooksPushEndpoint struct{}

func (WebhooksPushEndpoint) GetPath()    string { return "/api/v1/gitlab/webhooks/push" }
func (WebhooksPushEndpoint) GetMethod()  string { return http.MethodPost }
func (WebhooksPushEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for push events"
}

func (WebhooksPushEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.PushEventReqBody, pkg.None],
) httplib.Response[pkg.None] {
	fmt.Printf("req.Body: %v\n", req.Body)
	loglib.Logger.Info().
		RawJSON("body", []byte(fmt.Sprintf("%v", req.Body))).
		Msg("Received push webhook")
	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Push webhook received successfully",
		},
		Data: pkg.None{},
	}
}
