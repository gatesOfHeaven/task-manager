package envlib

import (
	"os"
	"strconv"
)

var DbConfig dbConfigType
var RedisConfig redisConfigType
var AuthConfig authConfigType
var JWTConfig jwtConfigType
var SMTPConfig smtpConfigType
var MinioConfig minioConfigType
var AppURL string

func Init() {
	loadPaths()

	DbConfig = dbConfigType{
		host:     os.Getenv("DB_HOST"),
		port:     os.Getenv("DB_PORT"),
		user:     os.Getenv("DB_USERNAME"),
		password: os.Getenv("DB_PASSWORD"),
		name:     os.Getenv("DB_NAME"),
	}

	RedisConfig = redisConfigType{
		host:     os.Getenv("REDIS_HOST"),
		port:     os.Getenv("REDIS_PORT"),
		password: os.Getenv("REDIS_PASSWORD"),
		db:       toInt(os.Getenv("REDIS_DB")),
	}

	AuthConfig = authConfigType{
		host:         os.Getenv("KEYCLOAK_HOST"),
		port:         os.Getenv("KEYCLOAK_PORT"),
		clientID:     os.Getenv("KEYCLOAK_APP_CLIENT_ID"),
		clientSecret: os.Getenv("KEYCLOAK_APP_CLIENT_SECRET"),
		realm:        os.Getenv("KEYCLOAK_REALM"),
		redirectURL:  os.Getenv("APP_URL"),
	}

	JWTConfig = jwtConfigType{
		secret:            os.Getenv("JWT_SECRET"),
		accessExpiryMin:   toInt(os.Getenv("JWT_ACCESS_EXPIRY_MIN")),
		refreshExpiryDays: toInt(os.Getenv("JWT_REFRESH_EXPIRY_DAYS")),
	}
	if JWTConfig.accessExpiryMin == 0 {
		JWTConfig.accessExpiryMin = 15
	}
	if JWTConfig.refreshExpiryDays == 0 {
		JWTConfig.refreshExpiryDays = 7
	}

	SMTPConfig = smtpConfigType{
		host:      os.Getenv("SMTP_HOST"),
		port:      toInt(os.Getenv("SMTP_PORT")),
		username:  os.Getenv("SMTP_USERNAME"),
		password:  os.Getenv("SMTP_PASSWORD"),
		fromEmail: os.Getenv("MAIL_FROM_EMAIL"),
		fromName:  os.Getenv("MAIL_FROM_NAME"),
	}

	region := os.Getenv("MINIO_REGION")
	if region == "" {
		region = "us-east-1"
	}
	MinioConfig = minioConfigType{
		endpoint:       os.Getenv("MINIO_ENDPOINT"),
		publicEndpoint: os.Getenv("MINIO_PUBLIC_ENDPOINT"),
		accessKey:      os.Getenv("MINIO_ACCESS_KEY"),
		secretKey:      os.Getenv("MINIO_SECRET_KEY"),
		bucket:         os.Getenv("MINIO_BUCKET"),
		region:         region,
		useSSL:         os.Getenv("MINIO_USE_SSL") == "true",
	}

	AppURL = os.Getenv("APP_URL")
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
