package account

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/email"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AccountHandler struct {
	logger      *otelzap.Logger
	pool        *database.Pool
	emailClient email.EmailClient
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, emailClient email.EmailClient) *AccountHandler {
	return &AccountHandler{logger, pool, emailClient}
}
