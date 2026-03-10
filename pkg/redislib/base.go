package redislib

import (
	"task-manager/pkg/envlib"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client

func Init() {
	Client = redis.NewClient(envlib.RedisConfig.GetGoRedisOptions())
}
