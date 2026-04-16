package cryptolib

import (
	"crypto/rsa"
	"math/big"
)

type JWK struct {
	Kid     string   `json:"kid"`
	Kty     string   `json:"kty"`
	Alg     string   `json:"alg"`
	Use     string   `json:"use"`
	N       string   `json:"n"`
	E       string   `json:"e"`
	X5c     []string `json:"x5c"`
	X5t     string   `json:"x5t"`
	X5tS256 string   `json:"x5t#S256"`
}

func RSAFromJWK(jwk JWK) (*rsa.PublicKey, error) {
	nBytes, err := Base64UrlDecode(jwk.N)
	if err != nil { return nil, err }

	eBytes, err := Base64UrlDecode(jwk.E)
	if err != nil { return nil, err }

	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}
	return &rsa.PublicKey{ N: new(big.Int).SetBytes(nBytes), E: e }, nil
}