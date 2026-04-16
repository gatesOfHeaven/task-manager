package cryptolib

import (
	"fmt"
	"strings"
	"task-manager/pkg/loglib"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type KeySet map[string]interface{}

type VerifyConfig struct {
	IssuerSuffix string
	Audience     string
}

func VerifyJWT[T jwt.Claims](
	tokenString string,
	claims T,
	keys KeySet,
	cfg VerifyConfig,
) (T, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}

			kidRaw, ok := t.Header["kid"]
			if !ok {
				return nil, fmt.Errorf("missing kid header")
			}
			kid, ok := kidRaw.(string)
			if !ok {
				return nil, fmt.Errorf("invalid kid header")
			}
			key, ok := keys[kid]
			loglib.Logger.Debug().
				Str("kid", kid).
				Bool("found", ok).
				RawJSON("keys", []byte(fmt.Sprintf("%v", keys))).
				Msg("looking up public key for JWT verification")
			if !ok {
				return nil, fmt.Errorf("public key not found for kid=%s", kid)
			}
			return key, nil
		},
	)

	if err != nil {
		return claims, err
	}
	if !token.Valid {
		return claims, fmt.Errorf("invalid token")
	}
	parsedClaims, ok := token.Claims.(T)
	if !ok {
		return claims, fmt.Errorf("invalid token claims type")
	}
	if err := validateRegisteredClaims(parsedClaims, cfg); err != nil {
		return claims, err
	}

	return parsedClaims, nil
}

func validateRegisteredClaims(claims jwt.Claims, cfg VerifyConfig) error {
	rc, ok := claims.(interface {
		GetExpirationTime() (*jwt.NumericDate, error)
		GetNotBefore() (*jwt.NumericDate, error)
		GetIssuer() (string, error)
		GetAudience() (jwt.ClaimStrings, error)
	})
	if !ok {
		return fmt.Errorf("claims do not support registered fields")
	}

	// exp
	now := time.Now()
	exp, err := rc.GetExpirationTime()
	if err != nil {
		return err
	}
	if exp != nil && now.After(exp.Time) {
		return fmt.Errorf("token expired")
	}

	nbf, err := rc.GetNotBefore()
	if err != nil {
		return err
	}
	if nbf != nil && now.Before(nbf.Time) {
		return fmt.Errorf("token not yet valid")
	}

	// iss
	if cfg.IssuerSuffix != "" {
		iss, err := rc.GetIssuer()
		if err != nil {
			return err
		}
		if !strings.HasSuffix(iss, cfg.IssuerSuffix) {
			return fmt.Errorf("invalid issuer: %s, expected: %s", iss, cfg.IssuerSuffix)
		}
	}

	// aud
	if cfg.Audience != "" {
		aud, err := rc.GetAudience()
		if err != nil {
			return err
		}

		found := false
		for _, a := range aud {
			if a == cfg.Audience {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("invalid audience: %v, expected: %s", aud, cfg.Audience)
		}
	}

	return nil
}