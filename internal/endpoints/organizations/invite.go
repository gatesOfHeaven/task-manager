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
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/redislib"
	"task-manager/pkg/workerlib"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type SendInviteEndpoint struct{}

func (SendInviteEndpoint) GetPath() string    { return "/api/v1/organizations/{orgId}/invite" }
func (SendInviteEndpoint) GetMethod() string  { return http.MethodPost }
func (SendInviteEndpoint) GetSummary() string { return "Invite a registered user to an organization" }

func (SendInviteEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.InviteBody, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	q := dblib.Queries()
	org := httplib.Resolve[db.Organization](req.Ctx)

	// Look up invitee by email
	invitee, err := q.GetUserByEmail(ctx, req.Body.Email)
	if err != nil {
		return httplib.ErrNotFound[pkg.None]("User not found")
	}

	// Check not already a member
	_, err = q.GetOrganizationMember(ctx, db.GetOrganizationMemberParams{
		Organization: org.ID,
		User:         invitee.ID,
	})
	if err == nil {
		return httplib.ErrConflict[pkg.None]("User is already a member of this organization")
	}

	roleID, err := dblib.ParseUUID(req.Body.RoleID)
	if err != nil {
		return httplib.ErrBadRequest[pkg.None]("Invalid role_id")
	}

	// Generate token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := pgtype.Timestamptz{Time: time.Now().Add(72 * time.Hour), Valid: true}

	// Create invite
	_, err = q.CreateOrgInvite(ctx, db.CreateOrgInviteParams{
		OrgID:     org.ID,
		UserID:    invitee.ID,
		RoleID:    roleID,
		InvitedBy: httplib.Resolve[db.User](req.Ctx).ID,
		Token:     token,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return httplib.ErrConflict[pkg.None]("A pending invite already exists for this user")
		}
		return httplib.ErrInternal[pkg.None](err)
	}

	// Enqueue invite email
	job := workerlib.Job{
		Type:    workerlib.JobTypeSendInviteEmail,
		UserID:  invitee.ID.String(),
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
