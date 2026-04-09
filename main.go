package main

import (
	"task-manager/internal/endpoints"
	"task-manager/pkg/dblib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"task-manager/pkg/mailerlib"
	"task-manager/pkg/redislib"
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
	go workerlib.Start()

	r.NotFound = httplib.NotFoundHandler
	r.MethodNotAllowed = httplib.NotFoundHandler
	r.PanicHandler = httplib.InternalServerErrorHandler
	r.GET("/openapi.json", httplib.SwaggerJSONHandler)
	r.GET("/openapi.yaml", httplib.SwaggerYAMLHandler)
	r.GET("/swagger-ui", httplib.SwaggerUIHandler)

	endpoints.Init(r)

	loglib.Logger.Info().Msg("🚀 Server running on http://localhost:8000")
	server := &fasthttp.Server{
		Handler: httplib.CORSMiddleware(httplib.RequestLogger(r.Handler)),
		Logger:  &loglib.CustomFastHttpLogger{},
	}
	if err := server.ListenAndServe(":8000"); err != nil {
		panic(err)
	}
}
