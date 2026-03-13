package httplib

import (
	"task-manager/pkg/loglib"
	"time"

	"github.com/valyala/fasthttp"
)

// RequestLogger wraps a fasthttp handler and logs every request with method, path, status, and duration.
func RequestLogger(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		start := time.Now()
		next(ctx)
		status := ctx.Response.StatusCode()
		event := loglib.Logger.Info()
		if status >= 500 {
			event = loglib.Logger.Error()
		} else if status >= 400 {
			event = loglib.Logger.Warn()
		}
		event.
			Str("method", string(ctx.Method())).
			Str("path", string(ctx.Path())).
			Int("status", status).
			Dur("duration", time.Since(start)).
			Msg("request")
	}
}
