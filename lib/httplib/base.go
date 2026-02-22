package httplib

import (
	"fmt"
	"net/http"
	"task-manager/lib"

	"github.com/valyala/fasthttp"
)

func NotFoundHandler(ctx *fasthttp.RequestCtx) {
	Response[lib.None]{
		StatusCode: http.StatusNotFound,
		Message: ResponseMessage{
			Code: "error.not-found",
			Text: fmt.Sprintf("No route for %s %s", ctx.Method(), ctx.Path()),
		},
		Data: lib.None{},
	}.Send(ctx)
}

func InternalServerErrorHandler(ctx *fasthttp.RequestCtx, err interface{}) {
	Response[lib.None]{
		StatusCode: http.StatusInternalServerError,
		Message: ResponseMessage{
			Code: "error.unknown",
			Text: fmt.Sprintf("An unknown error occurred: %v", err),
		},
		Data: lib.None{},
	}.Send(ctx)
}
