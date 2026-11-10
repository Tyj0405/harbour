package tenanthandler

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type TenantHandler struct {
	logger *otelzap.Logger
	pool   *database.Pool
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *TenantHandler {
	return &TenantHandler{logger, pool}
}
