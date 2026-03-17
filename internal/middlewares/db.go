package middlewares

import (
	"task-manager/internal/db"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/valyala/fasthttp"
)

var DbMiddleware = httplib.Middleware{
	Handle: func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler) {
		httplib.SaveToCtx(ctx, db.New(dblib.DbCtx))
		next(ctx)
	},
}