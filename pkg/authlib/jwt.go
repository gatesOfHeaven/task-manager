package authlib

import "github.com/golang-jwt/jwt/v5"

func ExtractJWTClaims(token string) (jwt.MapClaims, error) {
	parsedToken, _, err := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	if err != nil || parsedToken == nil {
		return jwt.MapClaims{}, err
	}
	return parsedToken.Claims.(jwt.MapClaims), err
}
