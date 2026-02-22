package cryptolib

import (
	"task-manager/lib/envlib"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(sub string, exp string) (string, error) {
	return jwt.NewWithClaims(
		jwt.SigningMethodRS256,
		jwt.MapClaims{"sub": sub, "exp": exp},
	).SignedString(envlib.KeysConfig.GetPrivateAuthKey())
	// if err != nil {
	// 	loglib.Logger.Error().Err(err).Msg("Failed to generate JWT")
	// }
}

func VerifyJWT(token string) (string, error) {
	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, jwt.ErrTokenUnverifiable
		}
		return envlib.KeysConfig.GetPublicAuthKey(), nil
	})
	if err != nil || parsedToken == nil {
		return "", err
	}
	return parsedToken.Claims.(jwt.MapClaims)["sub"].(string), err
}
