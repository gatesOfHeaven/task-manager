package middlewares

import (
	"database/sql"
	"errors"
	"strings"
	"task-manager/internal/db"
	"task-manager/internal/integrations"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/valyala/fasthttp"
)

var authMiddleware = httplib.Middleware{
	ID: "auth",
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		reqFromCookies, valid := httplib.NewRequest[pkg.None, pkg.None, pkg.None, fromCookie](ctx)
		tokenStr := reqFromCookies.Headers.AccessToken
		if !valid {
			reqFromHeader, valid := httplib.NewRequest[pkg.None, pkg.None, pkg.None, fromHeader](ctx)
			if !valid {
				httplib.ErrUnauthorized[pkg.None]("Invalid token").Send(ctx)
				return
			}
			tokenStr = reqFromHeader.Headers.Authorization
			tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
		}

		me, err := integrations.AuthService.AuthenticateUser(tokenStr)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				httplib.ErrForbidden[pkg.None]("Token expired").Send(ctx)
			} else {
				httplib.ErrUnauthorized[pkg.None]("Invalid token").Send(ctx)
			}
			return
		}
		httplib.SaveToCtx(ctx, me)
		next(ctx)
	},

	OpenApi: func(op *openapi3.Operation) {
		op.Security = &openapi3.SecurityRequirements{{"BearerAuth": {}}}
	},
}

var AuthInDBMiddleware = httplib.Middleware{
	ID: "auth-db",
	PreRequisites: []httplib.Middleware{authMiddleware},
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		me := httplib.GetFromCtx[dtos.UserDTO](ctx)
		myID, err := dblib.ParseUUID(me.ID)
		if err != nil {
			httplib.ErrUnauthorized[pkg.None]("Invalid user ID in token").Send(ctx)
			return
		}

		q := dblib.Queries()
		dbMe, err := q.GetUserByID(ctx, myID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				dbMe, err = q.CreateUser(ctx, db.CreateUserParams{ID: myID, Name: me.GetName(), Email: me.Email})
			}
			if err != nil {
				httplib.ErrInternal[pkg.None](err).Send(ctx)
				return
			}
		}
		httplib.SaveToCtx(ctx, dbMe)
		next(ctx)
	},
}

type fromCookie struct {
	AccessToken string `cookie:"access_token" validate:"required"`
}

type fromHeader struct {
	Authorization string `header:"Authorization" validate:"required"`
}