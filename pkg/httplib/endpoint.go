package httplib

import (
	"net/http"
	"strings"
	"sync"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

var registeredOptionsPaths sync.Map

type Endpoint[P, Q, B, H, R any] interface {
	GetPath() string
	GetMethod() string
	GetSummary() string
	Handle(req Request[P, Q, B, H]) Response[R]
}

type AnyEndpoint interface {
	GetPath() string
	GetMethod() string
	GetSummary() string
	Handle(req Request[any, any, any, any]) Response[any]
}

func RegisterEndpoint[P, Q, B, H, R any](r *router.Router, endpoint Endpoint[P, Q, B, H, R], middlewares []Middleware) {
	resolvedMiddlewares := resolveMiddlewares(middlewares)
	finalHandler := buildChain(endpoint, resolvedMiddlewares)
	path := endpoint.GetPath()
	method := endpoint.GetMethod()

	switch method {
	case http.MethodGet:
		r.GET(path, finalHandler)
	case http.MethodPost:
		r.POST(path, finalHandler)
	case http.MethodPut:
		r.PUT(path, finalHandler)
	case http.MethodDelete:
		r.DELETE(path, finalHandler)
	case http.MethodPatch:
		r.PATCH(path, finalHandler)
	default:
		panic("unsupported HTTP method: " + method)
	}

	registerOptionsOnce(r, path)
	op := GenerateSwaggerEndpoint[P, Q, B, H, R](path, method, endpoint.GetSummary())
	for _, m := range resolvedMiddlewares {
		if m.OpenApi != nil {
			m.OpenApi(op)
		}
	}
}

func buildChain[P, Q, B, H, R any](endpoint Endpoint[P, Q, B, H, R], middlewares []Middleware) fasthttp.RequestHandler {
	handler := endpointWrapper(endpoint)
	for i := len(middlewares) - 1; i >= 0; i-- {
		next := handler
		handler = middlewares[i].withNext(next)
	}
	return handler
}

func registerOptionsOnce(r *router.Router, path string) {
	if _, loaded := registeredOptionsPaths.LoadOrStore(path, struct{}{}); loaded {
		return
	}

	r.OPTIONS(path, func(ctx *fasthttp.RequestCtx) {
		origin := string(ctx.Request.Header.Peek("Origin"))
		if origin == "" {
			origin = "*"
		}
		ctx.Response.Header.Set("Access-Control-Allow-Origin", origin)
		ctx.Response.Header.Set("Access-Control-Allow-Credentials", "true")
		ctx.Response.Header.Set("Access-Control-Allow-Methods", strings.Join([]string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		}, ", "))
		ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
		ctx.SetStatusCode(fasthttp.StatusNoContent)
	})
}

func endpointWrapper[P, Q, B, H, R any](endpoint Endpoint[P, Q, B, H, R]) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		req, valid := NewRequest[P, Q, B, H](ctx)
		if !valid {
			return
		}
		endpoint.Handle(*req).Send(ctx)
	}
}
