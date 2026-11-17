package account

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AccountHandler struct {
	logger *otelzap.Logger
	pool   *database.Pool
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *AccountHandler {
	return &AccountHandler{logger, pool}
}
