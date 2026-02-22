package gitlab

import (
	"fmt"
	"net/http"
	"task-manager/app/resources/schemas"
	"task-manager/lib"
	"task-manager/lib/httplib"
	"task-manager/lib/loglib"
)

type WebhooksMergeRequestEndpoint struct{}

func (_ WebhooksMergeRequestEndpoint) GetPath() string { return "/gitlab/webhooks/merge-request" }

func (_ WebhooksMergeRequestEndpoint) GetMethod() string { return http.MethodPost }

func (_ WebhooksMergeRequestEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for merge request events"
}

func (_ WebhooksMergeRequestEndpoint) Handle(
	req httplib.Request[lib.None, lib.None, schemas.MergeRequestEventReqBody, lib.None],
) httplib.Response[lib.None] {
	fmt.Printf("req.Body: %v\n", req.Body)
	loglib.Logger.Info().
		RawJSON("body", []byte(fmt.Sprintf("%v", req.Body))).
		Msg("Received merge request webhook")
	return httplib.Response[lib.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Merge request webhook received successfully",
		},
		Data: lib.None{},
	}
}
