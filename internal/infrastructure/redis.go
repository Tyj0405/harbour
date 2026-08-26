package infrastructure

import (
	"fmt"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/redis/go-redis/v9"
)

func GetRedis(redisConfig *env.RedisConfig) *redis.Client {
	dsn := fmt.Sprintf(
		"redis://%s:%d",
		redisConfig.Host, redisConfig.Port,
	)
	opt, err := redis.ParseURL(dsn)
	if err != nil {
		panic(err)
	}
	client := redis.NewClient(opt)
	return client
}
