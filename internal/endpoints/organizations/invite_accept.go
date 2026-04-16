package organizations

import (
	"context"
	"net/http"
	"time"

	"task-manager/internal/db"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
)

type AcceptInviteEndpoint struct{}

func (AcceptInviteEndpoint) GetPath() string    { return "/api/v1/organizations/invite/accept" }
func (AcceptInviteEndpoint) GetMethod() string  { return http.MethodPost }
func (AcceptInviteEndpoint) GetSummary() string { return "Accept an organization invitation" }

func (AcceptInviteEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.AcceptInviteBody, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	q := dblib.Queries()

	invite, err := q.GetOrgInviteByToken(ctx, req.Body.Token)
	if err != nil {
		return httplib.ErrNotFound[pkg.None]("Invite not found")
	}

	// Verify invitee matches the authenticated user
	if invite.UserID != httplib.Resolve[db.User](req.Ctx).ID {
		return httplib.ErrForbidden[pkg.None]("This invite was not sent to you")
	}

	// Verify status is pending
	if invite.Status != "pending" {
		return httplib.ErrConflict[pkg.None]("Invite has already been " + invite.Status)
	}

	// Verify not expired
	if invite.ExpiresAt.Time.Before(time.Now()) {
		return httplib.ErrConflict[pkg.None]("Invite has expired")
	}

	// Create or restore org member (handles re-inviting previously removed members)
	_, err = q.UpsertOrganizationMember(ctx, db.UpsertOrganizationMemberParams{
		Organization: invite.OrgID,
		User:         invite.UserID,
		Role:         invite.RoleID,
		Status:       db.MemberStatusActive,
	})
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	// Mark invite accepted
	_, err = q.UpdateOrgInviteStatus(ctx, db.UpdateOrgInviteStatusParams{
		ID:     invite.ID,
		Status: "accepted",
	})
	if err != nil {
		return httplib.ErrInternal[pkg.None](err)
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Invitation accepted"},
	}
}
