# Integrations Package

## Overview

The integrations package contains adapters for external systems used by the API.

Current responsibility:
- Authentication integration with Keycloak OpenID Connect endpoints

Role in architecture:
- Provides a small service layer that hides external auth protocol details from HTTP endpoints and middleware
- Converts external auth payloads and JWT claims into internal DTOs used across the app
- Centralizes startup initialization for integration clients

## Core concepts

### Global integration services

The package exposes process-wide service instances:
- AuthService: handles token exchange, token verification, and logout in the external IdP

Services are initialized via Init() during application startup.

### Token lifecycle operations

AuthService supports the full auth token lifecycle:
- Exchange authorization code for access/refresh token pair
- Exchange refresh token for a new token pair
- Verify access token and map claims into a UserDTO
- Terminate session using refresh token

### Claims to DTO mapping

Verified JWT claims are mapped into internal user data:
- Keycloak claims (sub, preferred_username, given_name, family_name, email, email_verified)
- Mapped to dtos.UserDTO for downstream middleware and endpoint logic

## Architecture and design

### Integration boundary pattern

External HTTP and JWT logic stays inside this package:
- HTTP calls to OIDC token, certs, and logout endpoints are encapsulated here
- Endpoint handlers and middleware call AuthService methods without constructing external requests directly

### Stateful key cache for JWT verification

AuthService keeps an in-memory map of RSA public keys keyed by kid:
- Keys are fetched from the OIDC certs endpoint
- Reload is throttled by time (10 minute minimum interval)
- Verification uses all cached keys to resolve token kid

This reduces repeated cert fetches and keeps verification local for normal requests.

### Defense-in-depth claim validation

Verification combines generic JWT checks with provider-specific checks:
- Signature, expiration, not-before, and issuer suffix validation via cryptolib
- Authorized party (azp) must match configured client ID
- Issuer realm path is validated against configured auth base URL

### Lightweight bootstrap

Init() currently initializes auth integration by preloading public keys. The function is called from main startup flow before route handling begins.

## Key components

### Initialization

- Init(): package entry point for integration setup
- initAuthService(): prepares AuthService state and attempts initial public key load

### Auth service API

- AuthenticateUser(token): verifies access token and returns UserDTO
- GetJwtPairByAuthCode(code): OIDC authorization_code exchange
- GetJwtPairByRefreshToken(refreshToken): OIDC refresh_token exchange
- TerminateSession(refreshToken): OIDC logout call

### Internal auth mechanics

- fetchTokenPairs(code, refreshToken): shared token exchange implementation
- verifyAccessToken(token): token verification and claim checks
- reloadPublicKeys(): cert fetch + JWK to RSA conversion + cache refresh
- validateRealmIssuer(tokenIssuer, configuredBaseURL): realm path consistency check

### Data models

- KeycloakClaims: JWT claim model with conversion helper to UserDTO
- KeycloakOIDCTokensResponse: token endpoint response model
- KeycloakOIDCCertsResponse: certs endpoint response model

### GitLab integration placeholder

- GitlabService exists as a placeholder type and is not yet implemented or consumed.

## Usage examples

### Startup initialization

Main startup initializes integrations before endpoint registration is used for request handling:

	envlib.Init()
	loglib.Init()
	dblib.Init()
	integrations.Init()
	endpoints.Init(r)

### Exchange OTP code for tokens in auth endpoint

Typical endpoint flow:

	accessToken, refreshToken, err := integrations.AuthService.GetJwtPairByAuthCode(req.Body.Code)
	if err != nil {
		return httplib.ErrUnauthorized[schemas.AuthResponse]("Invalid OTP code")
	}

	user, err := integrations.AuthService.AuthenticateUser(accessToken.Value)
	if err != nil {
		return httplib.ErrUnauthorized[schemas.AuthResponse]("Invalid OTP code")
	}

### Refresh token pair

Refresh endpoint flow:

	accessToken, refreshToken, err := integrations.AuthService.GetJwtPairByRefreshToken(req.Headers.RefreshToken)
	if err != nil {
		return httplib.ErrUnauthorized[schemas.AuthResponse]("Invalid Refresh Token")
	}

### Middleware token authentication

Auth middleware validates bearer/cookie token and injects user context:

	me, err := integrations.AuthService.AuthenticateUser(tokenStr)
	if err != nil {
		// map JWT errors to unauthorized/forbidden response
		return
	}
	httplib.Provide(ctx, me)

### Logout flow

Logout endpoint invalidates session in IdP by refresh token:

	if err := integrations.AuthService.TerminateSession(req.Headers.RefreshToken); err != nil {
		return httplib.ErrUnauthorized[pkg.None]("Invalid or expired refresh token")
	}

## Notes for contributors

- Keep external auth protocol details inside this package.
- Extend via service methods that return internal DTOs, not provider-specific payloads.
- If adding new integrations, initialize them through Init() to preserve a single bootstrap entry point.
