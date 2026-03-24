package organizations

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/httplib"
)

type GetOrgEndpoint struct{}

func (GetOrgEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}" }
func (GetOrgEndpoint) GetMethod() string  { return http.MethodGet }
func (GetOrgEndpoint) GetSummary() string { return "Get an organization by ID" }

func (GetOrgEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, pkg.None, pkg.None],
) httplib.Response[schemas.OrgResponse] {
	org := httplib.GetFromCtx[db.Organization](req.Ctx)
	return httplib.Response[schemas.OrgResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "OK"},
		Data: schemas.OrgResponse{
			ID:          org.ID,
			Name:        org.Name,
			Description: org.Description,
			Owner:       org.Owner,
			CreatedAt:   org.CreatedAt,
		},
	}
}
