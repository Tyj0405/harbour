package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/anchoranger/harbour/cmd/server/bootstrap"
	"github.com/anchoranger/harbour/pkg/env"
)

func main() {
	ctx := context.Background()
	conf := env.LoadGlobalConfig()

	observability := bootstrap.GetObservability(ctx, &conf.Observability)
	logger := observability.Logger

	db := bootstrap.GetDatabase(ctx, logger, &conf.Database)
	redis := bootstrap.GetRedis(ctx, logger, &conf.Redis)
	defer redis.Close()
	handler := bootstrap.GetHandler(ctx, logger, db, redis, &conf)
	bootstrap.RunMigration(ctx, logger, db)

	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)

	s := &http.Server{
		Addr:      "0.0.0.0:8080",
		Handler:   handler,
		Protocols: p,
	}

	logger.Info("... Listening on")
	if err := s.ListenAndServe(); err != nil {
		logger.Fatal(fmt.Sprintf("listen failed: %v", err))
	}
}
