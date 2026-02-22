package gitlab

import (
	"fmt"
	"net/http"
	"task-manager/app/resources/schemas"
	"task-manager/lib"
	"task-manager/lib/httplib"
	"task-manager/lib/loglib"
)

type WebhooksPushEndpoint struct{}

func (_ WebhooksPushEndpoint) GetPath() string { return "/gitlab/webhooks/push" }

func (_ WebhooksPushEndpoint) GetMethod() string { return http.MethodPost }

func (_ WebhooksPushEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for push events"
}

func (_ WebhooksPushEndpoint) Handle(
	req httplib.Request[lib.None, lib.None, schemas.PushEventReqBody, lib.None],
) httplib.Response[lib.None] {
	fmt.Printf("req.Body: %v\n", req.Body)
	loglib.Logger.Info().
		RawJSON("body", []byte(fmt.Sprintf("%v", req.Body))).
		Msg("Received push webhook")
	return httplib.Response[lib.None]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Push webhook received successfully",
		},
		Data: lib.None{},
	}
}
