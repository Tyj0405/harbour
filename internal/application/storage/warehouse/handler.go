package warehouse

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type WarehouseHandler struct {
	pool   *database.Pool
	logger *otelzap.Logger
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *WarehouseHandler {
	return &WarehouseHandler{pool, logger}
}
