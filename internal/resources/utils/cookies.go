package utils

import (
	"time"

	"github.com/valyala/fasthttp"
)

const AccessTokenCookie = "access_token"
const RefreshTokenCookie = "refresh_token"
const GitLabTokenCookie = "gitlab_token"

// SetAccessTokenCookie writes the access token as an HttpOnly cookie.
func SetAccessTokenCookie(ctx *fasthttp.RequestCtx, token string, expiry time.Duration) {
	var c fasthttp.Cookie
	c.SetKey(AccessTokenCookie)
	c.SetValue(token)
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetSameSite(fasthttp.CookieSameSiteStrictMode)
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

// SetGitLabTokenCookie writes the GitLab OAuth2 access token as an HttpOnly cookie.
func SetGitLabTokenCookie(ctx *fasthttp.RequestCtx, token string) {
	var c fasthttp.Cookie
	c.SetKey(GitLabTokenCookie)
	c.SetValue(token)
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetSameSite(fasthttp.CookieSameSiteStrictMode)
	ctx.Response.Header.SetCookie(&c)
}

// ClearGitLabTokenCookie expires the GitLab token cookie immediately.
func ClearGitLabTokenCookie(ctx *fasthttp.RequestCtx) {
	var c fasthttp.Cookie
	c.SetKey(GitLabTokenCookie)
	c.SetValue("")
	c.SetPath("/")
	c.SetHTTPOnly(true)
	c.SetMaxAge(-1)
	ctx.Response.Header.SetCookie(&c)
}
