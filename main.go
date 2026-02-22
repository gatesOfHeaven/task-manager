package main

import (
	"task-manager/app/endpoints"
	"task-manager/lib/dblib"
	"task-manager/lib/envlib"
	"task-manager/lib/httplib"
	"task-manager/lib/loglib"
	"task-manager/lib/redislib"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

func main() {
	envlib.Init()
	dblib.Init()
	r := router.New()
	httplib.InitOpenAPI()
	loglib.Init()
	redislib.Init()

	r.NotFound = httplib.NotFoundHandler
	r.MethodNotAllowed = httplib.NotFoundHandler
	r.PanicHandler = httplib.InternalServerErrorHandler
	r.GET("/openapi.json", httplib.SwaggerJSONHandler)
	r.GET("/openapi.yaml", httplib.SwaggerYAMLHandler)
	r.GET("/swagger-ui", httplib.SwaggerUIHandler)

	endpoints.Init(r)

	loglib.Logger.Info().Msg("🚀 Server running on http://localhost:8000")
	server := &fasthttp.Server{
		Handler: r.Handler,
		Logger:  &loglib.CustomFastHttpLogger{},
	}
	if err := server.ListenAndServe(":8000"); err != nil {
		panic(err)
	}
}
