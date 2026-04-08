package organizations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"
	"task-manager/pkg/workerlib"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type SendInviteEndpoint struct{}

func (SendInviteEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/invite" }
func (SendInviteEndpoint) GetMethod() string  { return "POST" }
func (SendInviteEndpoint) GetSummary() string { return "Invite a registered user to an organization" }

func (SendInviteEndpoint) Handle(
	req httplib.Request[schemas.OrgPathParams, pkg.None, schemas.InviteBody, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	q := db.New(dblib.DbCtx)
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	orgID, err := conv.ParseUUID(req.PathParams.OrgID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid org ID"}}
	}

	inviterID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Look up invitee by email
	invitee, err := q.GetUserByEmail(ctx, req.Body.Email)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "User not found"}}
	}

	// Check not already a member
	_, err = q.GetOrganizationMember(ctx, db.GetOrganizationMemberParams{
		Organization: orgID,
		User:         invitee.ID,
	})
	if err == nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusConflict, Message: httplib.ResponseMessage{Code: "conflict", Text: "User is already a member of this organization"}}
	}

	roleID, err := conv.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusBadRequest, Message: httplib.ResponseMessage{Code: "bad-request", Text: "Invalid role_id"}}
	}

	// Generate token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := pgtype.Timestamptz{Time: time.Now().Add(72 * time.Hour), Valid: true}

	// Create invite
	_, err = q.CreateOrgInvite(ctx, db.CreateOrgInviteParams{
		OrgID:     orgID,
		UserID:    invitee.ID,
		RoleID:    roleID,
		InvitedBy: inviterID,
		Token:     token,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return httplib.Response[pkg.None]{StatusCode: http.StatusConflict, Message: httplib.ResponseMessage{Code: "conflict", Text: "A pending invite already exists for this user"}}
		}
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Fetch org name for email
	org, err := q.GetOrganizationByID(ctx, orgID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Enqueue invite email
	job := workerlib.Job{
		Type:    workerlib.JobTypeSendInviteEmail,
		UserID:  conv.UUIDToString(invitee.ID),
		Email:   invitee.Email,
		Name:    invitee.Name,
		OrgName: org.Name,
		Token:   token,
		Attempt: 0,
	}
	payload, _ := json.Marshal(job)
	redislib.Client.LPush(ctx, workerlib.MailQueueKey, string(payload))

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusCreated,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Invitation sent"},
	}
}
