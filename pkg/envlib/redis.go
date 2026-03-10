package envlib

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

type redisConfigType struct {
	host     string
	port     string
	password string
	db       int
}

func (c redisConfigType) GetConnectionString() string {
	if c.password != "" {
		return fmt.Sprintf("redis://:%s@%s:%s/%d", c.password, c.host, c.port, c.db)
	}
	return fmt.Sprintf("redis://%s:%s/%d", c.host, c.port, c.db)
}

func (c redisConfigType) GetGoRedisOptions() *redis.Options {
	return &redis.Options{
		Addr:     fmt.Sprintf("%s:%s", c.host, c.port),
		Password: c.password,
		DB:       c.db,
	}
}