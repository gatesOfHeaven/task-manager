package endpoints

import (
	"task-manager/app/endpoints/auth"
	"task-manager/app/endpoints/gitlab"
	"task-manager/lib/httplib"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	httplib.RegisterEndpoint(r, auth.CheckEmailEndpoint{})
	httplib.RegisterEndpoint(r, auth.SendAuthCodeEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksPushEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksMergeRequestEndpoint{})
}
