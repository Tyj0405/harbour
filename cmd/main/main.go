package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpchealth/v2"
	"github.com/redis/go-redis/v9"
	"github.com/urfave/cli/v3"

	"github.com/anchoranger/harbour/cmd/main/bootstrap"
	"github.com/anchoranger/harbour/internal/env"
)

func main() {
	cmd := &cli.Command{
		Name:  "harbour",
		Usage: "Harbour API server application.",
		Commands: []*cli.Command{
			{
				Name:  "seed",
				Usage: "Run the database migration and seeding",
				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name:  "tenant",
						Usage: "Tenant schema to initialize.",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					conf := env.LoadGlobalConfig()

					bootstrap.RunRootMigration(conf.Database)

					for _, schema := range cmd.StringSlice("tenant") {
						bootstrap.RunTenantMigration(conf.Database, schema)
					}

					return nil
				},
			},
			{
				Name:  "server",
				Usage: "Run the backend server",
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name:  "host",
						Value: "0.0.0.0:8080",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					host := cmd.StringArg("host")

					conf := env.LoadGlobalConfig()

					observability := bootstrap.GetObservability(ctx, conf.Observability)
					logger := observability.Logger

					pool := bootstrap.GetDatabase(ctx, logger, conf.Database)
					defer pool.Close()

					redisClient := bootstrap.GetRedis(ctx, logger, conf.Redis)
					defer func(redis *redis.Client) { _ = redis.Close() }(redisClient)

					bootstrap.RunFullRootMigration(conf.Database)

					handler := bootstrap.GetHandler(ctx, pool, redisClient, logger, conf)

					p := new(http.Protocols)
					p.SetHTTP1(true)
					p.SetUnencryptedHTTP2(true)

					var s *http.Server
					if conf.Environment == env.DevEnvironment {
						// nolint:gosec // intentional lack of read and write timeout for dev environment for debugger
						s = &http.Server{
							Addr:      host,
							Handler:   handler,
							Protocols: p,
						}
					} else {
						s = &http.Server{
							Addr:      host,
							Handler:   handler,
							Protocols: p,
							// https://blog.cloudflare.com/the-complete-guide-to-golang-net-http-timeouts/
							ReadTimeout:  5 * time.Second,
							WriteTimeout: 10 * time.Second,
						}
					}

					logger.Info(fmt.Sprintf("... Listening on %s", host))
					return s.ListenAndServe()
				},
			},
			{
				Name:  "healthcheck",
				Usage: "Healthcheck the server",
				Arguments: []cli.Argument{
					&cli.StringArg{
						Name: "url",
					},
					&cli.StringArg{
						Name:  "service",
						Value: "",
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					var (
						url     = cmd.StringArg("url")
						service = cmd.StringArg("service")
					)

					client := connect.NewClient(connecthttp.NewTransport(http.DefaultClient, url))
					healthcheck := grpchealth.NewClient(client)
					res, err := healthcheck.Check(context.Background(), &grpchealth.CheckRequest{Service: service})
					if err == nil {
						fmt.Println(res)
					}
					return err
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		panic(err)
	}
}
