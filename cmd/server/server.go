package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/anchoranger/harbour/cmd/server/bootstrap"
	"github.com/anchoranger/harbour/pkg/env"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	conf := env.LoadGlobalConfig()

	observability := bootstrap.GetObservability(ctx, &conf.Observability)
	logger := observability.Logger

	db := bootstrap.GetDatabase(ctx, logger, &conf.Database)
	defer func(db *pgx.Conn, ctx context.Context) { _ = db.Close(ctx) }(db, ctx)

	redisClient := bootstrap.GetRedis(ctx, logger, &conf.Redis)
	defer func(redis *redis.Client) { _ = redis.Close() }(redisClient)

	handler := bootstrap.GetHandler(ctx, logger, db, redisClient, &conf)

	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)

	s := &http.Server{
		Addr:      "0.0.0.0:8080",
		Handler:   handler,
		Protocols: p,
	}

	logger.Info("... Listening on 0.0.0.0:8080")
	if err := s.ListenAndServe(); err != nil {
		logger.Fatal(fmt.Sprintf("listen failed: %v", err))
	}
}
