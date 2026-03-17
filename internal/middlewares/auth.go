package middlewares

import (
	"strings"
	"task-manager/internal/integrations"
	"task-manager/pkg"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

var AuthMiddleware = httplib.Middleware{
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		headers, valid := httplib.GetRequestHeaders[AuthenticateMiddlewareReqHeaders](ctx)
		if !valid {
			return
		}

		user, err := integrations.AuthService.AuthenticateUser(strings.Replace(headers.Authorization, "Bearer ", "", 1))
		if err != nil {
			httplib.Response[pkg.None]{
				StatusCode: fasthttp.StatusUnauthorized,
				Message: httplib.ResponseMessage{
					Code: "unauthorized",
					Text: "Unauthorized",
				},
			}.Send(ctx)
		}

		httplib.SaveToCtx(ctx, user)
		next(ctx)
	},

	OpenApi: func(op *openapi3.Operation) {
		op.Security = &openapi3.SecurityRequirements{{ "BearerAuth": {} }}
	},
}

type AuthenticateMiddlewareReqHeaders struct {
	Authorization string `header:"Authorization" validate:"required"`
}
