package infrastructure

import (
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpchealth/v2"
	"connectrpc.com/grpcreflect/v2"
	"connectrpc.com/validate"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/incident/v1/incidentv1connect"
	"github.com/anchoranger/harbour/gen/harbour/task/v1/taskv1connect"
	"github.com/anchoranger/harbour/gen/harbour/tenant/v1/tenantv1connect"
	incidenthandler "github.com/anchoranger/harbour/internal/application/incident/handlers"
	taskhandler "github.com/anchoranger/harbour/internal/application/task/handlers"
	tenanthandler "github.com/anchoranger/harbour/internal/application/tenant/handlers"

	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	authhandler "github.com/anchoranger/harbour/internal/application/auth/handlers"
	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/interceptor"
)

func NewHandler(pool *database.Pool, redis *redis.Client, logger *otelzap.Logger, global env.GlobalConfig) http.Handler {
	checker := grpchealth.NewStaticChecker(
		"harbour.auth.v1.AuthService",
		"harbour.incident.v1.IncidentService",
		"harbour.task.v1.TaskService",
	)

	jwtManager := auth.NewJwtManager(auth.JwtConfiguration{
		AccessToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Access.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Access.ExpireSeconds) * time.Second,
		},
		RefreshToken: auth.JwtTokenConfiguration{
			SecretKey: []byte(global.Jwt.Refresh.EncryptKey),
			ExpireIn:  time.Duration(global.Jwt.Refresh.ExpireSeconds) * time.Second,
		},
	})
	authManager := auth.NewAuthManager(pool, redis, jwtManager)

	server := connect.NewServer(
		interceptor.NewAuthInterceptor(authManager),
		validate.NewServerInterceptor(),
	)
	if global.Environment == env.DevEnvironment {
		grpcreflect.Register(server)
	}
	grpchealth.Register(server, checker)
	authv1connect.RegisterAuthServiceHandler(server, authhandler.NewHandler(pool, logger, authManager))
	incidentv1connect.RegisterIncidentServiceHandler(server, incidenthandler.NewHandler(pool, logger))
	taskv1connect.RegisterTaskServiceHandler(server, taskhandler.NewHandler(pool, logger))
	tenantv1connect.RegisterTenantServiceHandler(server, tenanthandler.NewHandler(pool, logger))

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)

	return mux
}
