package integrations

import (
	"crypto/rsa"
	"fmt"
	"net/http"
	"net/url"
	"task-manager/internal/resources/dtos"
	"task-manager/pkg"
	"task-manager/pkg/cryptolib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
	"task-manager/pkg/loglib"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type authServiceType struct {
	publicKeys   map[string]*rsa.PublicKey
	lastKeyFetch time.Time
}

var AuthService authServiceType

func initAuthService() error {
	AuthService = authServiceType{}
	return AuthService.reloadPublicKeys()
}

func (s *authServiceType) AuthenticateUser(token string) (dtos.UserDTO, error) {
	claims, err := s.verifyAccessToken(token)
	if err != nil {
		return dtos.UserDTO{}, err
	}
	return claims.ToUserDTO(), nil
}

func (s authServiceType) GetJwtPairByAuthCode(code string) (dtos.Token, dtos.Token, error) {
	return s.fetchTokenPairs(code, "")
}

func (s authServiceType) GetJwtPairByRefreshToken(refreshToken string) (dtos.Token, dtos.Token, error) {
	return s.fetchTokenPairs("", refreshToken)
}

func (s authServiceType) GetIdentityProviderToken(provider string, keycloakToken string) (string, error) {
	res, err := httplib.Client[keycloakBrokerTokenResponse]{
		URI:    fmt.Sprintf("%s/broker/%s/token", envlib.AuthConfig.GetBaseUrl(), provider),
		Method: http.MethodGet,
		Headers: map[string]string{
			"Authorization": "Bearer " + keycloakToken,
		},
	}.Do()
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to retrieve identity provider token from Keycloak")
	}
	return res.Data.AccessToken, nil
}

func (s authServiceType) TerminateSession(refreshToken string) error {
	res, err := httplib.Client[pkg.None]{
		URI:     fmt.Sprintf("%s/protocol/openid-connect/logout", envlib.AuthConfig.GetBaseUrl()),
		Method:  http.MethodPost,
		Headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		Body: map[string]string{
			"client_id":     envlib.AuthConfig.GetClientID(),
			"client_secret": envlib.AuthConfig.GetClientSecret(),
			"refresh_token": refreshToken,
		},
	}.Do()
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusNoContent {
		return fmt.Errorf("failed to terminate session: %s %v", res.Message.Text, res.Data)
	}
	return nil
}

func (_ authServiceType) fetchTokenPairs(code string, refreshToken string) (dtos.Token, dtos.Token, error) {
	grantType := "authorization_code"
	if refreshToken != "" {
		grantType = "refresh_token"
	}

	res, err := httplib.Client[KeycloakOIDCTokensResponse]{
		URI:     fmt.Sprintf("%s/protocol/openid-connect/token", envlib.AuthConfig.GetBaseUrl()),
		Method:  http.MethodPost,
		Headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		Body: map[string]string{
			"client_id":     envlib.AuthConfig.GetClientID(),
			"client_secret": envlib.AuthConfig.GetClientSecret(),
			"grant_type":    grantType,
			"code":          code,
			"refresh_token": refreshToken,
			"redirect_uri":  envlib.AuthConfig.GetRedirectURL(),
		},
	}.Do()

	if err != nil {
		return dtos.Token{}, dtos.Token{}, err
	}
	if res.StatusCode != http.StatusOK {
		return dtos.Token{}, dtos.Token{}, fmt.Errorf("failed to get tokens: %s %v", res.Message.Text, res.Data)
	}
	return dtos.Token{Type: "Bearer", ExpiresIn: res.Data.ExpiresIn, Value: res.Data.AccessToken},
		dtos.Token{Type: "Bearer", ExpiresIn: res.Data.RefreshExpiresIn, Value: res.Data.RefreshToken},
		nil
}

func (s *authServiceType) verifyAccessToken(token string) (*KeycloakClaims, error) {
	if len(s.publicKeys) == 0 {
		if err := s.reloadPublicKeys(); err != nil {
			return nil, err
		}
	}

	keys := make(cryptolib.KeySet)
	for kid, key := range s.publicKeys {
		keys[kid] = key
	}

	claims, err := cryptolib.VerifyJWT(token, &KeycloakClaims{}, keys, cryptolib.VerifyConfig{
		IssuerSuffix: envlib.AuthConfig.GetRealmRelativePath(),
		// Audience:     envlib.AuthConfig.GetClientID(),
	})
	if err != nil {
		return nil, err
	}
	if claims.AuthorizedParty != envlib.AuthConfig.GetClientID() {
		return nil, fmt.Errorf("invalid authorized party")
	}
	if err := s.validateRealmIssuer(claims.Issuer, envlib.AuthConfig.GetBaseUrl()); err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *authServiceType) extractPublicKey(kid string) (*rsa.PublicKey, error) {
	if key, exists := s.publicKeys[kid]; exists {
		return key, nil
	}
	s.reloadPublicKeys()
	if key, exists := s.publicKeys[kid]; exists {
		return key, nil
	}
	return nil, fmt.Errorf("public key not found")
}

func (s *authServiceType) reloadPublicKeys() error {
	if s.lastKeyFetch != (time.Time{}) && time.Since(s.lastKeyFetch) < time.Minute*10 {
		loglib.Logger.Debug().Time("lastKeyFetch", s.lastKeyFetch).Msg("skipping public key reload - fetched recently")
		return nil
	}

	res, err := httplib.Client[KeycloakOIDCCertsResponse]{
		URI:    fmt.Sprintf("%s/protocol/openid-connect/certs", envlib.AuthConfig.GetBaseUrl()),
		Method: http.MethodGet,
	}.Do()
	if err != nil {
		loglib.Logger.Error().
			Err(err).
			Int("statusCode", res.StatusCode).
			Msg("failed to fetch JWT public keys")
		return fmt.Errorf("failed to fetch JWT public keys: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		loglib.Logger.Error().
			Err(err).
			Int("statusCode", res.StatusCode).
			Msg("failed to fetch JWT public keys")
		return fmt.Errorf("failed to fetch JWT public keys: %s %v", res.Message.Text, res.Data)
	}

	keys := make(map[string]*rsa.PublicKey)
	loglib.Logger.Debug().Int("keyCount", len(res.Data.Keys)).Msg("fetched JWT public keys")
	for i, jwk := range res.Data.Keys {
		key, err := cryptolib.RSAFromJWK(jwk)
		loglib.Logger.Debug().Str("kid", jwk.Kid).Int("index", i).Msg("processing JWK for public key reload")
		if err != nil {
			return fmt.Errorf("failed to parse JWK: %w", err)
		}
		keys[jwk.Kid] = key
	}
	s.publicKeys = keys
	s.lastKeyFetch = time.Now()
	return nil
}

func (_ authServiceType) validateRealmIssuer(tokenIssuer string, configuredBaseURL string) error {
	tokenURL, err := url.Parse(tokenIssuer)
	if err != nil {
		return fmt.Errorf("invalid issuer claim")
	}
	configuredURL, err := url.Parse(configuredBaseURL)
	if err != nil {
		return fmt.Errorf("invalid configured issuer")
	}

	if tokenURL.Path != configuredURL.Path {
		return fmt.Errorf("invalid issuer realm")
	}

	return nil
}

type KeycloakClaims struct {
	Sub               string `json:"sub"`
	PreferredUsername string `json:"preferred_username"`
	GivenName         string `json:"given_name"`
	FamilyName        string `json:"family_name"`
	Email             string `json:"email"`
	EmailVerified     bool   `json:"email_verified"`
	AuthorizedParty   string `json:"azp"`

	jwt.RegisteredClaims
}

func (c KeycloakClaims) ToUserDTO() dtos.UserDTO {
	return dtos.UserDTO{
		ID:              c.Sub,
		Username:        c.PreferredUsername,
		FirstName:       c.GivenName,
		LastName:        c.FamilyName,
		Email:           c.Email,
		IsEmailVerified: c.EmailVerified,
	}
}

type KeycloakOIDCTokensResponse struct {
	AccessToken      string `json:"access_token" validate:"required"`
	ExpiresIn        int64  `json:"expires_in" validate:"required"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" validate:"required"`
	RefreshToken     string `json:"refresh_token" validate:"required"`
	TokenType        string `json:"token_type" validate:"required"`
	IdToken          string `json:"id_token" validate:"required"`
	NotBeforePolicy  int64  `json:"not-before-policy" validate:"required"`
	SessionState     string `json:"session_state" validate:"required"`
	Scope            string `json:"scope" validate:"required"`
}

type KeycloakOIDCCertsResponse struct {
	Keys []cryptolib.JWK `json:"keys" validate:"required"`
}

type keycloakBrokerTokenResponse struct {
	AccessToken string `json:"access_token"`
}
