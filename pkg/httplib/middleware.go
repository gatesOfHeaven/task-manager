package httplib

import (
	"task-manager/pkg"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/valyala/fasthttp"
)

type Middleware struct {
	ID 		      string
	PreRequisites []Middleware
	Handle        func(ctx *fasthttp.RequestCtx, next fasthttp.RequestHandler)
	OpenApi       func(op *openapi3.Operation)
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
	ctx.SetUserValue(ctxKey[T]{}, value)
}

func GetFromCtx[T any](ctx *fasthttp.RequestCtx) T {
	return ctx.UserValue(ctxKey[T]{}).(T)
}

type ctxKey[T any] struct {}

func resolveMiddlewares(input []Middleware) []Middleware {
	visited := make(map[string]bool)
	result := make([]Middleware, 0)

	visiting := make(map[string]bool)
	var dfs func(m Middleware)
	dfs = func(m Middleware) {
		if visiting[m.ID] {
			panic("cyclic middleware dependency: " + m.ID)
		}
		if visited[m.ID] {
			return
		}

		visiting[m.ID] = true
		for _, pre := range m.PreRequisites {
			dfs(pre)
		}

		visiting[m.ID] = false
		visited[m.ID] = true
		result = append(result, m)
	}

	for _, m := range input {
		dfs(m)
	}
	return result
}