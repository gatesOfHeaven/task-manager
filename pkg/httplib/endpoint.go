package httplib

import (
	"net/http"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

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

// Middleware is a fasthttp handler that returns false to abort the chain.
type Middleware func(ctx *fasthttp.RequestCtx) bool

// RegisterProtectedEndpoint registers an endpoint behind one or more middleware functions.
// Middleware runs in order; if any returns false the request is aborted.
func RegisterProtectedEndpoint[P, Q, B, H, R any](
	r *router.Router,
	handler Endpoint[P, Q, B, H, R],
	middlewares ...Middleware,
) {
	finalHandler := func(ctx *fasthttp.RequestCtx) {
		for _, m := range middlewares {
			if !m(ctx) {
				return
			}
		}
		req, errs := NewRequest[P, Q, B, H](ctx)
		if len(errs) > 0 {
			Response[[]FieldError]{
				StatusCode: http.StatusUnprocessableEntity,
				Message: ResponseMessage{
					Code: "validation-error",
					Text: "There were validation errors",
				},
				Data: errs,
			}.Send(ctx)
			return
		}
		resp := handler.Handle(*req)
		resp.Send(ctx)
	}

	path := handler.GetPath()
	method := handler.GetMethod()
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
	GenerateSwaggerEndpoint[P, Q, B, H, R](path, method, handler.GetSummary(), true)
}

func RegisterEndpoint[P, Q, B, H, R any](r *router.Router, handler Endpoint[P, Q, B, H, R]) {
	finalHandler := func(ctx *fasthttp.RequestCtx) {
		req, errs := NewRequest[P, Q, B, H](ctx)
		if len(errs) > 0 {
			Response[[]FieldError]{
				StatusCode: http.StatusUnprocessableEntity,
				Message: ResponseMessage{
					Code: "validation-error",
					Text: "There were validation errors",
				},
				Data: errs,
			}.Send(ctx)
			return
		}

		resp := handler.Handle(*req)
		resp.Send(ctx)
	}

	path := handler.GetPath()
	method := handler.GetMethod()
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
	GenerateSwaggerEndpoint[P, Q, B, H, R](path, method, handler.GetSummary(), false)
}
