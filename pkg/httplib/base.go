package httplib

import (
	"fmt"
	"net/http"
	"task-manager/pkg"
	"task-manager/pkg/loglib"

	"github.com/valyala/fasthttp"
)

func NotFoundHandler(ctx *fasthttp.RequestCtx) {
	Response[pkg.None]{
		StatusCode: http.StatusNotFound,
		Message: ResponseMessage{
			Code: "error.not-found",
			Text: fmt.Sprintf("No route for %s %s", ctx.Method(), ctx.Path()),
		},
		Data: pkg.None{},
	}.Send(ctx)
}

func InternalServerErrorHandler(ctx *fasthttp.RequestCtx, err interface{}) {
	loglib.Logger.Error().Interface("error", err).Msg("Internal server error")
	Response[pkg.None]{
		StatusCode: http.StatusInternalServerError,
		Message: ResponseMessage{
			Code: "error.unknown",
			Text: fmt.Sprintf("An unknown error occurred: %v", err),
		},
		Data: pkg.None{},
	}.Send(ctx)
}
