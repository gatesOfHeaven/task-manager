package cryptolib

import "encoding/base64"

func Base64UrlDecode(data string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(data)
}

func Base64UrlEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}