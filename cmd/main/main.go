package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"connectrpc.com/grpchealth"
	"github.com/anchoranger/harbour/cmd/main/bootstrap"
	"github.com/anchoranger/harbour/internal/env"
	"github.com/redis/go-redis/v9"
	"github.com/urfave/cli/v3"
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

					root := bootstrap.GetRootMigrator(conf.Database)
					if err := root.Up(); err != nil {
						return err
					}

					for _, schema := range cmd.StringSlice("tenant") {
						tenant := bootstrap.GetTenantMigrator(conf.Database, schema)
						if err := tenant.Up(); err != nil {
							return err
						}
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
					var (
						host = cmd.StringArg("host")
					)

					conf := env.LoadGlobalConfig()

					observability := bootstrap.GetObservability(ctx, conf.Observability)
					logger := observability.Logger

					pool := bootstrap.GetDatabase(ctx, logger, conf.Database)
					defer pool.Close()

					redisClient := bootstrap.GetRedis(ctx, logger, conf.Redis)
					defer func(redis *redis.Client) { _ = redis.Close() }(redisClient)

					handler := bootstrap.GetHandler(ctx, logger, pool, redisClient)

					p := new(http.Protocols)
					p.SetHTTP1(true)
					p.SetUnencryptedHTTP2(true)

					s := &http.Server{
						Addr:      host,
						Handler:   handler,
						Protocols: p,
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

					client := grpchealth.NewClient(http.DefaultClient, url)
					res, err := client.Check(context.Background(), &grpchealth.CheckRequest{Service: service})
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
