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

type UserReorderStatusesEndpoint struct{}

func (UserReorderStatusesEndpoint) GetPath() string    { return "/api/v1/users/me/statuses/reorder" }
func (UserReorderStatusesEndpoint) GetMethod() string  { return http.MethodPut }
func (UserReorderStatusesEndpoint) GetSummary() string { return "Reorder personal statuses" }

func (UserReorderStatusesEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.ReorderStatusesBody, pkg.None],
) httplib.Response[[]schemas.StatusResponse] {
	me := httplib.Resolve[db.User](req.Ctx)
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

	// Fetch all user-owned statuses — all must be present.
	userOwned, err := q.ListUserOwnedStatuses(req.Ctx, me.ID)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	// Fetch system statuses — optional (omission = hide).
	systemStatuses, err := q.ListSystemStatuses(req.Ctx)
	if err != nil {
		return httplib.ErrInternal[[]schemas.StatusResponse](err)
	}

	// Build allowed ID set.
	allowed := make(map[pgtype.UUID]bool)
	for _, s := range userOwned {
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

	// Validate: all user-owned statuses must be included.
	for _, s := range userOwned {
		if !submittedSet[s.ID] {
			return httplib.ErrUnprocessable[[]schemas.StatusResponse]("All personal statuses must be included in the ordered list")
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
		if err = q.UpsertUserStatusPreferences(req.Ctx, db.UpsertUserStatusPreferencesParams{
			Column1: orderedIDs,
			Column2: me.ID,
		}); err != nil {
			return httplib.ErrInternal[[]schemas.StatusResponse](err)
		}
	}

	if len(omittedSystemIDs) > 0 {
		if err = q.DeleteUserStatusPreferencesByIDs(req.Ctx, db.DeleteUserStatusPreferencesByIDsParams{
			UserID:  me.ID,
			Column2: omittedSystemIDs,
		}); err != nil {
			return httplib.ErrInternal[[]schemas.StatusResponse](err)
		}
	}

	// Return the updated ordered list.
	updated, err := q.ListUserStatuses(req.Ctx, me.ID)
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
