package authlib

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"task-manager/pkg/envlib"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthUser is stored in request context by JWT middleware.
type AuthUser struct {
	ID    string
	Email string
}

type accessClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type refreshClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateAccessToken(userID, email string) (string, error) {
	claims := accessClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(envlib.JWTConfig.GetAccessExpiry())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(envlib.JWTConfig.GetSecret())
}

func GenerateRefreshToken(userID, email string) (tokenStr, jti string, err error) {
	b := make([]byte, 16)
	if _, err = rand.Read(b); err != nil {
		return
	}
	jti = hex.EncodeToString(b)

	claims := refreshClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(envlib.JWTConfig.GetRefreshExpiry())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tokenStr, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(envlib.JWTConfig.GetSecret())
	return
}

func VerifyAccessToken(tokenStr string) (*AuthUser, error) {
	tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")
	token, err := jwt.ParseWithClaims(tokenStr, &accessClaims{}, keyFunc)
	if err != nil {
		return nil, err
	}
	c, ok := token.Claims.(*accessClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return &AuthUser{ID: c.UserID, Email: c.Email}, nil
}

type RefreshPayload struct {
	JTI    string
	UserID string
	Email  string
}

func VerifyRefreshToken(tokenStr string) (*RefreshPayload, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &refreshClaims{}, keyFunc)
	if err != nil {
		return nil, err
	}
	c, ok := token.Claims.(*refreshClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return &RefreshPayload{JTI: c.ID, UserID: c.UserID, Email: c.Email}, nil
}

// ExtractJWTClaims parses a token without verifying the signature (legacy Keycloak usage).
func ExtractJWTClaims(token string) (jwt.MapClaims, error) {
	parsedToken, _, err := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	if err != nil || parsedToken == nil {
		return jwt.MapClaims{}, err
	}
	return parsedToken.Claims.(jwt.MapClaims), err
}

func keyFunc(t *jwt.Token) (interface{}, error) {
	if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, errors.New("unexpected signing method")
	}
	return envlib.JWTConfig.GetSecret(), nil
}
