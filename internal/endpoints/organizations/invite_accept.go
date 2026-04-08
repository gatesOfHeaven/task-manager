package organizations

import (
	"context"
	"net/http"
	"time"

	"task-manager/internal/db"
	"task-manager/pkg"
	"task-manager/pkg/authlib"
	"task-manager/pkg/conv"
	"task-manager/pkg/dblib"
	"task-manager/pkg/httplib"
	"task-manager/internal/resources/schemas"
)

type AcceptInviteEndpoint struct{}

func (AcceptInviteEndpoint) GetPath() string    { return "/api/v1/organizations/invite/accept" }
func (AcceptInviteEndpoint) GetMethod() string  { return "POST" }
func (AcceptInviteEndpoint) GetSummary() string { return "Accept an organization invitation" }

func (AcceptInviteEndpoint) Handle(
	req httplib.Request[pkg.None, pkg.None, schemas.AcceptInviteBody, pkg.None],
) httplib.Response[pkg.None] {
	ctx := context.Background()
	q := db.New(dblib.DbCtx)
	authUser := req.Ctx.UserValue("auth_user").(*authlib.AuthUser)

	invite, err := q.GetOrgInviteByToken(ctx, req.Body.Token)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusNotFound, Message: httplib.ResponseMessage{Code: "not-found", Text: "Invite not found"}}
	}

	// Verify invitee matches the authenticated user
	authUserID, err := conv.ParseUUID(authUser.ID)
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}
	if invite.UserID != authUserID {
		return httplib.Response[pkg.None]{StatusCode: http.StatusForbidden, Message: httplib.ResponseMessage{Code: "forbidden", Text: "This invite was not sent to you"}}
	}

	// Verify status is pending
	if invite.Status != "pending" {
		return httplib.Response[pkg.None]{StatusCode: http.StatusConflict, Message: httplib.ResponseMessage{Code: "conflict", Text: "Invite has already been " + invite.Status}}
	}

	// Verify not expired
	if invite.ExpiresAt.Time.Before(time.Now()) {
		return httplib.Response[pkg.None]{StatusCode: http.StatusGone, Message: httplib.ResponseMessage{Code: "gone", Text: "Invite has expired"}}
	}

	// Create or restore org member (handles re-inviting previously removed members)
	_, err = q.UpsertOrganizationMember(ctx, db.UpsertOrganizationMemberParams{
		Organization: invite.OrgID,
		User:         invite.UserID,
		Role:         invite.RoleID,
		Status:       db.MemberStatusActive,
	})
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	// Mark invite accepted
	_, err = q.UpdateOrgInviteStatus(ctx, db.UpdateOrgInviteStatusParams{
		ID:     invite.ID,
		Status: "accepted",
	})
	if err != nil {
		return httplib.Response[pkg.None]{StatusCode: http.StatusInternalServerError, Message: httplib.ResponseMessage{Code: "internal-error", Text: "Internal server error"}}
	}

	return httplib.Response[pkg.None]{
		StatusCode: http.StatusOK,
		Message:    httplib.ResponseMessage{Code: "success", Text: "Invitation accepted"},
	}
}
