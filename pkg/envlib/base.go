package envlib

import (
	"os"
	"strconv"
)

var AppConfig appConfigType
var DbConfig dbConfigType
var RedisConfig redisConfigType
var AuthConfig authConfigType
var SMTPConfig smtpConfigType
var MinioConfig minioConfigType
var LLMConfig llmConfigType

func Init() {

	AppConfig = appConfigType{
		UI_URL:    os.Getenv("APP_URL"),
		API_URL:   os.Getenv("API_URL"),
		LOG_LEVEL: os.Getenv("LOG_LEVEL"),
	}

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
		redirectURL:  AppConfig.UI_URL,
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

	LLMConfig = llmConfigType{
		OpenAIKey:    os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:  os.Getenv("OPENAI_MODEL"), // e.g. gpt-4o
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
		DefaultModel: os.Getenv("DEFAULT_LLM_MODEL"),
	}
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
