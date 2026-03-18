package endpoints

import (
	"task-manager/internal/endpoints/auth"
	"task-manager/internal/endpoints/gitlab"
	"task-manager/pkg/httplib"

	"github.com/fasthttp/router"
)

func Init(r *router.Router) {
	httplib.RegisterEndpoint(r, auth.AuthByOTPEndpoint{})
	httplib.RegisterEndpoint(r, auth.RefreshTokensEndpoint{})
	httplib.RegisterEndpoint(r, auth.MeEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksPushEndpoint{})
	httplib.RegisterEndpoint(r, gitlab.WebhooksMergeRequestEndpoint{})
}
