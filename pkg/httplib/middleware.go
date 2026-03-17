package httplib

import (
	"task-manager/pkg"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

type Middleware struct {
	Handle  func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler)
	OpenApi func(op *openapi3.Operation)
}

func (m Middleware) withNext(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		m.Handle(ctx, next)
	}
}

func GetRequestHeaders[H any](ctx *fasthttp.RequestCtx) (H, bool) {
	request, valid := NewRequest[pkg.None, pkg.None, pkg.None, H](ctx)
	if !valid {
		var zero H
		return zero, false
	}
	return request.Headers, true
}

func SaveToCtx[T any](ctx *fasthttp.RequestCtx, value T) {
	var key T
	ctx.SetUserValue(key, value)
}

func GetFromCtx[T any](ctx *fasthttp.RequestCtx, key T) T {
	return ctx.UserValue(key).(T)
}

func NoMiddlewares() []Middleware {
	return []Middleware{}
}