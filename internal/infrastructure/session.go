package infrastructure

import (
	"time"

	"github.com/alexedwards/scs/goredisstore"
	"github.com/alexedwards/scs/v2"
	"github.com/redis/go-redis/v9"
)

func GetSessionManager(redisClient *redis.Client) *scs.SessionManager {
	sessionManager := scs.New()
	sessionManager.Store = goredisstore.New(redisClient)
	sessionManager.Lifetime = 24 * time.Hour
	return sessionManager
}
