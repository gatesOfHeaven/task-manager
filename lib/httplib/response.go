package httplib

import (
	"encoding/json"
	"task-manager/lib"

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
}

func ResponseFromError(err error, statusCode int, messageCode string) Response[lib.None] {
	return Response[lib.None]{
		StatusCode: statusCode,
		Message: ResponseMessage{
			Code: messageCode,
			Text: err.Error(),
		},
		Data: lib.None{},
	}
}
