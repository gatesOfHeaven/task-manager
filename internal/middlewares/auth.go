package middlewares

import (
	"database/sql"
	"errors"
	"strings"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/valyala/fasthttp"
)

var accessTokenCookie = "access_token"

func AuthMiddleware(fetchFromDB bool) httplib.Middleware {
	return httplib.Middleware{
		Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
			tokenStr := string(ctx.Request.Header.Cookie(accessTokenCookie))
			if tokenStr == "" {
				req, valid := httplib.NewRequest[pkg.None, pkg.None, pkg.None, AuthenticateMiddlewareReqHeaders](ctx)
				if !valid {
					httplib.ErrUnauthorized[pkg.None]("Invalid token").Send(ctx)
					return
				}
				tokenStr = req.Headers.Authorization
				tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
			}

			me, err := authlib.VerifyAccessToken(tokenStr)
			if err != nil {
				if errors.Is(err, jwt.ErrTokenExpired) {
					httplib.ErrForbidden[pkg.None]("Token expired").Send(ctx)
				} else {
					httplib.ErrUnauthorized[pkg.None]("Invalid token").Send(ctx)
				}
				return
			}
			httplib.SaveToCtx(ctx, me)

			if fetchFromDB {
				myID, err := dblib.ParseUUID(me.ID)
				if err != nil {
					httplib.ErrUnauthorized[pkg.None]("Invalid user ID in token").Send(ctx)
					return
				}
				dbMe, err := dblib.Queries().GetUserByID(ctx, myID)
				if err != nil {
					if errors.Is(err, sql.ErrNoRows) {
						httplib.ErrUnauthorized[pkg.None]("User not found").Send(ctx)
						return
					}
					httplib.ErrInternal[pkg.None](err).Send(ctx)
					return
				}
				httplib.SaveToCtx(ctx, dbMe)
			}
			next(ctx)
		},

		OpenApi: func(op *openapi3.Operation) {
			op.Security = &openapi3.SecurityRequirements{{ "BearerAuth": {} }}
		},
	}
}

type AuthenticateMiddlewareReqHeaders struct {
	Authorization string `header:"Authorization" validate:"required"`
}