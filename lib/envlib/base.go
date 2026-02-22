package envlib

import (
	"os"
	"strconv"
)

var DbConfig dbConfigType
var SmtpConfig smtpConfigType
var RedisConfig redisConfigType
var KeysConfig keysConfigType

func Init() {
	loadPaths()
	KeysConfig = keysConfigType{}

	DbConfig = dbConfigType{
		host:     os.Getenv("DB_HOST"),
		port:     os.Getenv("DB_PORT"),
		user:     os.Getenv("DB_USER"),
		password: os.Getenv("DB_PASSWORD"),
		name:     os.Getenv("DB_NAME"),
	}

	SmtpConfig = smtpConfigType{
		host:     os.Getenv("SMTP_HOST"),
		port:     toInt(os.Getenv("SMTP_PORT")),
		user:     os.Getenv("SMTP_USER"),
		password: os.Getenv("SMTP_PASSWORD"),
	}

	RedisConfig = redisConfigType{
		host:     os.Getenv("REDIS_HOST"),
		port:     os.Getenv("REDIS_PORT"),
		password: os.Getenv("REDIS_PASSWORD"),
		db:       toInt(os.Getenv("REDIS_DB")),
	}
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}