package middlewares

import (
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"

	"github.com/valyala/fasthttp"
)

var LogActivityMiddleware = httplib.Middleware{
	ID: "log-activity",
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		method := string(ctx.Method())
		path := string(ctx.Path())
		loglib.Logger.Debug().
			Str("method", method).
			Str("path", path).
			Bytes("body", ctx.Request.Body()).
			Msg("Incoming request")
		next(ctx)
		loglib.Logger.Debug().
			Str("method", method).
			Str("path", path).
			Int("statusCode", ctx.Response.StatusCode()).
			Bytes("responseBody", ctx.Response.Body()).
			Msg("Outgoing response")
	},
}