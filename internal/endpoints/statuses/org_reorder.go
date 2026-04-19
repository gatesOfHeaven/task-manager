package statuses

import (
	"net/http"
	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"

	"github.com/jackc/pgx/v5/pgtype"
)

type OrgReorderStatusesEndpoint struct{}

func (OrgReorderStatusesEndpoint) GetPath() string {
	return "/api/v1/organizations/{orgId}/statuses/reorder"
}
func (OrgReorderStatusesEndpoint) GetMethod() string  { return http.MethodPut }
func (OrgReorderStatusesEndpoint) GetSummary() string { return "Reorder org statuses" }

func (OrgReorderStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.ReorderStatusesBody, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	org := httplib.Resolve[db.Organization](req.Ctx)
	q := dblib.Queries()

	// Parse submitted IDs.
	orderedIDs := make([]pgtype.UUID, 0, len(req.Body.OrderedIDs))
	submittedSet := make(map[pgtype.UUID]bool, len(req.Body.OrderedIDs))
	for _, raw := range req.Body.OrderedIDs {
		id, err := dblib.ParseUUID(raw)
		if err != nil {
			return httplib.ErrUnprocessable[[]schemas.StatusResponse]("Invalid status ID: " + raw)
		}
		orderedIDs = append(orderedIDs, id)
		submittedSet[id] = true
	}

	// Fetch all org-owned statuses — all of these must be present in the list.
	orgOwned, err := q.ListOrgOwnedStatuses(req.Ctx, org.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	// Fetch system statuses — optional in the list (omission = hide).
	systemStatuses, err := q.ListSystemStatuses(req.Ctx)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	// Build allowed ID set (org-owned + system).
	allowed := make(map[pgtype.UUID]bool)
	for _, s := range orgOwned {
		allowed[s.ID] = true
	}
	for _, s := range systemStatuses {
		allowed[s.ID] = true
	}

	// Validate: no foreign IDs.
	for _, id := range orderedIDs {
		if !allowed[id] {
			return httplib.ErrUnprocessable[[]schemas.StatusResponse]("Unknown or foreign status ID")
		}
	}

	// Determine which system statuses were omitted — delete their preference rows.
	var omittedSystemIDs []pgtype.UUID
	for _, s := range systemStatuses {
		if !submittedSet[s.ID] {
			omittedSystemIDs = append(omittedSystemIDs, s.ID)
		}
	}

	if len(orderedIDs) > 0 {
		if err = q.UpsertOrgStatusPreferences(req.Ctx, db.UpsertOrgStatusPreferencesParams{
			Column1: orderedIDs,
			Column2: org.ID,
		}); err != nil {
			return httplib.ErrInternal[[]schemas.StatusResponse](err)
		}
	}

	if len(omittedSystemIDs) > 0 {
		if err = q.DeleteOrgStatusPreferencesByIDs(req.Ctx, db.DeleteOrgStatusPreferencesByIDsParams{
			OrgID:   org.ID,
			Column2: omittedSystemIDs,
		}); err != nil {
			return httplib.ErrInternal[[]schemas.StatusResponse](err)
		}
	}

	// Return the updated ordered list.
	updated, err := q.ListOrgStatuses(req.Ctx, org.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	response := make([]schemas.StatusResponse, len(updated))
	for i, s := range updated {
		response[i] = statusResponse(s)
	}

	return httplib.Response[[]schemas.StatusResponse]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Statuses reordered"},
		Data:       response,
	}
}
