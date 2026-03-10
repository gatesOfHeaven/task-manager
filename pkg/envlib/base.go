package envlib

import (
	"os"
	"strconv"
)

var DbConfig dbConfigType
var RedisConfig redisConfigType
var AuthConfig authConfigType

func Init() {
	loadPaths()

	DbConfig = dbConfigType{
		host:     os.Getenv("DB_HOST"),
		port:     os.Getenv("DB_PORT"),
		user:     os.Getenv("DB_USER"),
		password: os.Getenv("DB_PASSWORD"),
		name:     os.Getenv("DB_NAME"),
	}

	RedisConfig = redisConfigType{
		// host:     os.Getenv("REDIS_HOST"),
		// port:     os.Getenv("REDIS_PORT"),
		// password: os.Getenv("REDIS_PASSWORD"),
		// db:       toInt(os.Getenv("REDIS_DB")),
	}

	AuthConfig = authConfigType{
		host:         os.Getenv("KEYCLOAK_HOST"),
		port:         os.Getenv("KEYCLOAK_PORT"),
		clientID:     os.Getenv("KEYCLOAK_APP_CLIENT_ID"),
		clientSecret: os.Getenv("KEYCLOAK_APP_CLIENT_SECRET"),
		realm:        os.Getenv("KEYCLOAK_REALM"),
		redirectURL:  os.Getenv("KEYCLOAK_REDIRECT_URL"),
		https:        os.Getenv("KEYCLOAK_HTTPS") == "true",
	}
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}