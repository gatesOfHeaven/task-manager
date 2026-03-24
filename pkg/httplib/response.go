package httplib

import (
	"encoding/json"
	"net/http"
	"task-manager/pkg/loglib"

	"github.com/valyala/fasthttp"
)

type ResponseMessage struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

type Response[T any] struct {
	StatusCode int             `json:"-"`
	Message    ResponseMessage `json:"message"`
	Data       T               `json:"data"`
}

func (r Response[T]) Send(ctx *fasthttp.RequestCtx) {
	body, err := json.Marshal(r)
	if err != nil {
		ctx.Error("failed to encode response", fasthttp.StatusInternalServerError)
		return
	}
	ctx.SetStatusCode(r.StatusCode)
	ctx.Response.Header.Set(fasthttp.HeaderContentType, "application/json")
	ctx.SetBody(body)
	if r.StatusCode >= 500 {
		loglib.Logger.Error().
			Int("status", r.StatusCode).
			Str("code", r.Message.Code).
			Str("text", r.Message.Text).
			Str("path", string(ctx.Path())).
			Str("method", string(ctx.Method())).
			Msg("server error")
	}
}

func (r Response[T]) IsSuccess() bool {
	return r.StatusCode >= http.StatusOK && r.StatusCode < http.StatusMultipleChoices
}

func (r Response[T]) IsClientError() bool {
	return r.StatusCode >= http.StatusBadRequest && r.StatusCode < http.StatusInternalServerError
}

func (r Response[T]) IsServerError() bool {
	return r.StatusCode >= http.StatusInternalServerError
}

func (r Response[T]) IsError() bool {
	return r.IsClientError() || r.IsServerError()
}