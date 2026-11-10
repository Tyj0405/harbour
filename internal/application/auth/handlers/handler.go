package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/application/auth/services"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AuthHandler struct {
	logger      *otelzap.Logger
	authManager *auth.AuthManager
	service     *services.AuthService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, authManager *auth.AuthManager) *AuthHandler {
	return &AuthHandler{logger, authManager, &services.AuthService{Pool: pool}}
}
