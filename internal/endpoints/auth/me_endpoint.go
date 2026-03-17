package auth

import (
	"net/http"
	"task-manager/internal/middlewares"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type MeEndpoint struct{}

func (_ MeEndpoint) GetPath() string { return "/auth/me" }

func (_ MeEndpoint) GetMethod() string { return http.MethodGet }

func (_ MeEndpoint) GetSummary() string {
	return "Get current authenticated user info"
}

func (_ MeEndpoint) GetMiddlewares() []httplib.Middleware {
	return []httplib.Middleware{middlewares.AuthMiddleware}
}

func (_ MeEndpoint) Handle(req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None]) httplib.Response[dtos.UserDTO] {
	return httplib.Response[dtos.UserDTO]{
		StatusCode: http.StatusOK,
		Message: httplib.ResponseMessage{
			Code: "success",
			Text: "Authenticated user info retrieved successfully",
		},
		Data: httplib.GetFromCtx(req.Ctx, dtos.UserDTO{}),
	}
}