package middleware

import (
	"errors"
	"strings"
	"task-manager/pkg/authlib"
	"task-manager/pkg/httplib"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/valyala/fasthttp"
)

const AccessTokenCookie = "access_token"
const RefreshTokenCookie = "refresh_token"

// RequireAuth validates the access token from the HttpOnly cookie or
// Authorization: Bearer header (cookie takes priority).
// Returns 401 if missing/invalid, 403 if expired.
func RequireAuth(ctx *fasthttp.RequestCtx) bool {
	tokenStr := string(ctx.Request.Header.Cookie(AccessTokenCookie))
	if tokenStr == "" {
		header := string(ctx.Request.Header.Peek("Authorization"))
		tokenStr = strings.TrimPrefix(header, "Bearer ")
	}

	if tokenStr == "" {
		httplib.ErrUnauthorized("Missing access token").Send(ctx)
		return false
	}

	user, err := authlib.VerifyAccessToken(tokenStr)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			httplib.ErrForbidden("Token expired").Send(ctx)
		} else {
			httplib.ErrUnauthorized("Invalid token").Send(ctx)
		}
		return false
	}

	ctx.SetUserValue("auth_user", user)
	return true
}

// SetAccessTokenCookie writes the access token as an HttpOnly cookie.
func SetAccessTokenCookie(ctx *fasthttp.RequestCtx, token string, expiry time.Duration) {
	var c fasthttp.Cookie
	c.SetKey(AccessTokenCookie)
	c.SetValue(token)
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetMaxAge(int(expiry.Seconds()))
	ctx.Response.Header.SetCookie(&c)
}

// SetRefreshTokenCookie writes the refresh token as an HttpOnly cookie.
func SetRefreshTokenCookie(ctx *fasthttp.RequestCtx, token string, expiry time.Duration) {
	var c fasthttp.Cookie
	c.SetKey(RefreshTokenCookie)
	c.SetValue(token)
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetMaxAge(int(expiry.Seconds()))
	ctx.Response.Header.SetCookie(&c)
}

// ClearRefreshTokenCookie expires the refresh token cookie immediately.
func ClearRefreshTokenCookie(ctx *fasthttp.RequestCtx) {
	var c fasthttp.Cookie
	c.SetKey(RefreshTokenCookie)
	c.SetValue("")
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetMaxAge(-1)
	ctx.Response.Header.SetCookie(&c)
}

// ClearAccessTokenCookie expires the access token cookie immediately.
func ClearAccessTokenCookie(ctx *fasthttp.RequestCtx) {
	var c fasthttp.Cookie
	c.SetKey(AccessTokenCookie)
	c.SetValue("")
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetMaxAge(-1)
	ctx.Response.Header.SetCookie(&c)
}
