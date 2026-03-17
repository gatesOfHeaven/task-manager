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

func (_ WebhooksMergeRequestEndpoint) GetPath() string { return "/gitlab/webhooks/merge-request" }

func (_ WebhooksMergeRequestEndpoint) GetMethod() string { return http.MethodPost }

func (_ WebhooksMergeRequestEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for merge request events"
}

func (_ WebhooksMergeRequestEndpoint) GetMiddlewares() []httplib.Middleware { return httplib.NoMiddlewares() }

func (_ WebhooksMergeRequestEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.MergeRequestEventReqBody, pkg.None],
) httplib.Response[pkg.None] {
	fmt.Printf("req.Body: %v\n", req.Body)
	loglib.Logger.Info().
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
