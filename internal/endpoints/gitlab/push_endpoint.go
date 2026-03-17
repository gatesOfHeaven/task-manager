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

func (_ WebhooksPushEndpoint) GetPath() string { return "/gitlab/webhooks/push" }

func (_ WebhooksPushEndpoint) GetMethod() string { return http.MethodPost }

func (_ WebhooksPushEndpoint) GetSummary() string {
	return "Receive GitLab webhooks for push events"
}

func (_ WebhooksPushEndpoint) GetMiddlewares() []httplib.Middleware { return httplib.NoMiddlewares() }

func (_ WebhooksPushEndpoint) Handle(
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
