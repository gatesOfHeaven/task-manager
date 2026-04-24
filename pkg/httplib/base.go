package httplib

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"task-manager/pkg"
	"task-manager/pkg/loglib"

	"github.com/valyala/fasthttp"
)

var allowedMethodsHeader = strings.Join([]string{
	http.MethodGet,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
	http.MethodOptions,
}, ", ")

func OptionsHandler(ctx *fasthttp.RequestCtx) {
	origin := string(ctx.Request.Header.Peek("Origin"))
	if origin == "" {
		origin = "*"
	}
	ctx.Response.Header.Set("Access-Control-Allow-Origin", origin)
	ctx.Response.Header.Set("Access-Control-Allow-Credentials", "true")
	ctx.Response.Header.Set("Access-Control-Allow-Methods", allowedMethodsHeader)
	ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
	ctx.SetStatusCode(fasthttp.StatusNoContent)
}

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
	loglib.Logger.Error().
		Interface("error", err).
		Str("stack", string(debug.Stack())).
		Msg("Internal server error")
	Response[pkg.None]{
		StatusCode: http.StatusInternalServerError,
		Message: ResponseMessage{
			Code: "error.unknown",
			Text: fmt.Sprintf("An unknown error occurred: %v", err),
		},
		Data: pkg.None{},
	}.Send(ctx)
}
