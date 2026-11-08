package infrastructure

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/validate"
	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	"github.com/anchoranger/harbour/internal/auth/handlers"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/middleware"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func NewHandler(db *database.Pool, logger *otelzap.Logger, redis *redis.Client) http.Handler {
	checker := grpchealth.NewStaticChecker(
		"harbour.auth.v1.AuthService",
	)

	sessionManager := GetSessionManager(redis)
	authManager := &auth.AuthManager{Session: sessionManager}

	mux := http.NewServeMux()
	mux.Handle(grpchealth.NewHandler(checker))
	mux.Handle(authv1connect.NewAuthServiceHandler(handlers.NewAuthHandler(db, authManager), connect.WithInterceptors(validate.NewInterceptor())))

	middlewares := middleware.GetMiddlewares(logger, sessionManager)
	return middlewares.Then(mux.ServeHTTP)

}
