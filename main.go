package main

import (
	"task-manager/internal/endpoints"
	"task-manager/internal/integrations"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/mailerlib"
	"task-manager/pkg/redislib"
	"task-manager/pkg/storagelib"
	"task-manager/pkg/workerlib"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

func main() {
	envlib.Init()
	loglib.Init()
	dblib.Init()
	r := router.New()
	httplib.InitOpenAPI()
	redislib.Init()
	mailerlib.Init()
	storagelib.Init()
	go workerlib.Start()
	go workerlib.StartAttachmentCleanup()

	r.NotFound = httplib.NotFoundHandler
	r.MethodNotAllowed = httplib.NotFoundHandler
	r.PanicHandler = httplib.InternalServerErrorHandler
	r.GlobalOPTIONS = func(ctx *fasthttp.RequestCtx) {
		origin := string(ctx.Request.Header.Peek("Origin"))
		if origin == "" {
			origin = "*"
		}
		ctx.Response.Header.Set("Access-Control-Allow-Origin", origin)
		ctx.Response.Header.Set("Access-Control-Allow-Credentials", "true")
		ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		ctx.SetStatusCode(fasthttp.StatusNoContent)
	}
	r.GET("/openapi.json", httplib.SwaggerJSONHandler)
	r.GET("/openapi.yaml", httplib.SwaggerYAMLHandler)
	r.GET("/swagger-ui", httplib.SwaggerUIHandler)

	integrations.Init()
	endpoints.Init(r)

	loglib.Logger.Info().
		Str("swaggerUrl", "http://localhost:8000/swagger-ui").
		Msg("🚀 Server running on http://localhost:8000")
	server := &fasthttp.Server{
		Handler: r.Handler,
		Logger:  &loglib.CustomFastHttpLogger{},
		ReadBufferSize: 32 * 1024,
	}
	if err := server.ListenAndServe(":8000"); err != nil {
		panic(err)
	}
}
