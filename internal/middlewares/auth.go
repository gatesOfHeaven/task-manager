package middlewares

import (
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

var authMiddleware = httplib.Middleware{
	ID: "auth",
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		tokenStr := string(ctx.Request.Header.Cookie("access_token"))
		if tokenStr == "" {
			tokenStr = strings.TrimPrefix(
				string(ctx.Request.Header.Peek("Authorization")),
				"Bearer ",
			)
		}
		if tokenStr == "" {
			httplib.ErrUnauthorized[pkg.None]("Missing token").Send(ctx)
			return
		}

		me, err := integrations.AuthService.AuthenticateUser(tokenStr)
		if err != nil {
			httplib.ErrUnauthorized[pkg.None]("Token expired").Send(ctx)
			return
		}
		httplib.Provide(ctx, me)
		next(ctx)
	},

	OpenApi: func(op *openapi3.Operation) {
		op.Security = &openapi3.SecurityRequirements{{"BearerAuth": {}}}
	},
}

var AuthInDBMiddleware = httplib.Middleware{
	ID:            "auth-db",
	PreRequisites: []httplib.Middleware{authMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		me := httplib.Resolve[dtos.UserDTO](ctx)
		dbMe, err := dblib.Queries().UpsertUser(ctx, db.UpsertUserParams{
			ID:    me.GetUUID(),
			Name:  me.GetName(),
			Email: me.Email,
		})
		if err != nil {
			httplib.ErrInternal[pkg.None](err).Send(ctx)
			return
		}
		httplib.Provide(ctx, dbMe)
		next(ctx)
	},
}
