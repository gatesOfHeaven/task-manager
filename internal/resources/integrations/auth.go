package integrations

import (
	"fmt"
	"net/http"
	"task-manager/internal/resources/dtos"
	"task-manager/internal/resources/schemas"
	"task-manager/pkg/authlib"
	"task-manager/pkg/envlib"
	"task-manager/pkg/httplib"
)

type AuthService struct{}

func (_ AuthService) UserFromToken(token string) (dtos.UserDTO, error) {
	claims, err := authlib.ExtractJWTClaims(token)
	if err != nil {
		return dtos.UserDTO{}, err
	}
	return dtos.UserDTO{
		Id:              claims["sub"].(string),
		Username:        claims["preferred_username"].(string),
		FirstName:       claims["given_name"].(string),
		LastName:        claims["family_name"].(string),
		Email:           claims["email"].(string),
		IsEmailVerified: claims["email_verified"].(bool),
	}, nil
}

func (s AuthService) GetAccessRefreshJwtsByAuthCode(code string) (dtos.Token, dtos.Token, error) {
	res, err := httplib.Client[schemas.KeycloakOIDCTokensResBody]{
		URI: fmt.Sprintf("%s/protocol/openid-connect/token", envlib.AuthConfig.GetBaseUrl()),
		Method: http.MethodPost,
		Headers: map[string]string{ "Content-Type": "application/x-www-form-urlencoded" },
		Body: map[string]string {
			"client_id":     envlib.AuthConfig.GetClientID(),
			"client_secret": envlib.AuthConfig.GetClientSecret(),
			"grant_type":    "authorization_code",
			"code":          code,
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