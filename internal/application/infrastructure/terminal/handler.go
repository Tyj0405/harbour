package terminal

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type TerminalHandler struct {
	pool   *database.Pool
	logger *otelzap.Logger
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *TerminalHandler {
	return &TerminalHandler{pool, logger}
}
