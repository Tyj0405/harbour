package account

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/email"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AccountHandler struct {
	logger      *otelzap.Logger
	pool        *database.Pool
	emailClient email.EmailClient
	authManager *auth.AuthManager
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, emailClient email.EmailClient, authManager *auth.AuthManager) *AccountHandler {
	return &AccountHandler{logger, pool, emailClient, authManager}
}
