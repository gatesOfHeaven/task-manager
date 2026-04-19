package statuses

import (
	"net/http"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type SystemListStatusesEndpoint struct{}

func (SystemListStatusesEndpoint) GetPath() string    { return "/api/v1/statuses" }
func (SystemListStatusesEndpoint) GetMethod() string  { return http.MethodGet }
func (SystemListStatusesEndpoint) GetSummary() string { return "List system statuses" }

func (SystemListStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	dbStatuses, err := dblib.Queries().ListSystemStatuses(req.Ctx)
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
