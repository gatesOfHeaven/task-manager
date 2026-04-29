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

func getEnvWithDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func Init() {

	AppConfig = appConfigType{
		UI_URL:    getEnvWithDefault("APP_URL", "http://localhost:3000"),
		API_URL:   getEnvWithDefault("API_URL", "http://localhost:8000"),
		LOG_LEVEL: getEnvWithDefault("LOG_LEVEL", "info"),
	}

	DbConfig = dbConfigType{
		host:     getEnvWithDefault("DB_HOST", "localhost"),
		port:     getEnvWithDefault("DB_PORT", "5432"),
		user:     getEnvWithDefault("DB_USERNAME", "me"),
		password: getEnvWithDefault("DB_PASSWORD", "pass"),
		name:     getEnvWithDefault("DB_NAME", "master"),
	}

	RedisConfig = redisConfigType{
		host:     getEnvWithDefault("REDIS_HOST", "localhost"),
		port:     getEnvWithDefault("REDIS_PORT", "6379"),
		password: getEnvWithDefault("REDIS_PASSWORD", ""),
		db:       toInt(getEnvWithDefault("REDIS_DB", "0")),
	}

	AuthConfig = authConfigType{
		host:         getEnvWithDefault("KEYCLOAK_HOST", "auth.stackview.me"),
		port:         getEnvWithDefault("KEYCLOAK_PORT", "443"),
		clientID:     getEnvWithDefault("KEYCLOAK_APP_CLIENT_ID", "app"),
		clientSecret: getEnvWithDefault("KEYCLOAK_APP_CLIENT_SECRET", "secret"),
		realm:        getEnvWithDefault("KEYCLOAK_REALM", "app"),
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
		secretKey:      getEnvWithDefault("MINIO_SECRET_KEY", "minioadmin"),
		bucket:         getEnvWithDefault("MINIO_BUCKET", "task-manager"),
		region:         getEnvWithDefault("MINIO_REGION", "us-east-1"),
		useSSL:         getEnvWithDefault("MINIO_USE_SSL", "false") == "true",
	}

	LLMConfig = llmConfigType{
		OpenAIKey:       getEnvWithDefault("OPENAI_API_KEY", ""),
		OpenAIModel:     getEnvWithDefault("OPENAI_MODEL", "gpt-5.4-mini"), // e.g. gpt-4o
		AnthropicKey:    getEnvWithDefault("ANTHROPIC_API_KEY", ""),
		DefaultModel:    getEnvWithDefault("DEFAULT_LLM_MODEL", ""),
		DailyTokenLimit: toInt(getEnvWithDefault("LLM_DAILY_TOKEN_LIMIT", "50000")),
	}
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
