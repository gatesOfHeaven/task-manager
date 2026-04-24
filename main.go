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
	"task-manager/pkg/workerlib/ai_review_worker"
	"task-manager/pkg/workerlib/mail_worker"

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
	go mail_worker.Start()
	go workerlib.StartAttachmentCleanup()
	ai_review_worker.InitAndStartWorker()

	r.NotFound = httplib.NotFoundHandler
	r.MethodNotAllowed = httplib.NotFoundHandler
	r.PanicHandler = httplib.InternalServerErrorHandler
	r.GlobalOPTIONS = httplib.OptionsHandler
	r.GET("/openapi.json", httplib.SwaggerJSONHandler)
	r.GET("/openapi.yaml", httplib.SwaggerYAMLHandler)
	r.GET("/swagger-ui", httplib.SwaggerUIHandler)

	integrations.Init()
	endpoints.Init(r)

	loglib.Logger.Info().
		Str("swaggerUrl", "http://localhost:8000/swagger-ui").
		Msg("🚀 Server running on http://localhost:8000")
	server := &fasthttp.Server{
		Handler:        r.Handler,
		Logger:         &loglib.CustomFastHttpLogger{},
		ReadBufferSize: 32 * 1024,
	}
	if err := server.ListenAndServe(":8000"); err != nil {
		panic(err)
	}
}
