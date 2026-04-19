package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type UserListStatusesEndpoint struct{}

func (UserListStatusesEndpoint) GetPath() string    { return "/api/v1/users/me/statuses" }
func (UserListStatusesEndpoint) GetMethod() string  { return http.MethodGet }
func (UserListStatusesEndpoint) GetSummary() string { return "List personal statuses (system + user's own)" }

func (UserListStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	me := httplib.Resolve[db.User](req.Ctx)

	dbStatuses, err := dblib.Queries().ListUserStatuses(req.Ctx, me.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	response := make([]schemas.StatusResponse, len(dbStatuses))
	for i, s := range dbStatuses {
		response[i] = statusResponse(s)
	}

	return httplib.Response[[]schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Statuses retrieved"},
		Data:       response,
	}
}
