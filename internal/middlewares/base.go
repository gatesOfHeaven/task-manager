package middlewares

import "task-manager/pkg/httplib"

var defaultMiddlewares = []httplib.Middleware{
	CORSSMiddleware,
	LogActivityMiddleware,
}

func WithDefaultMiddlewares(middlewares ...httplib.Middleware) []httplib.Middleware {
	return append(defaultMiddlewares, middlewares...)
}