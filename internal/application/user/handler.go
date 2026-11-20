package user

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type UserHandler struct {
	pool   *database.Pool
	logger *otelzap.Logger
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *UserHandler {
	return &UserHandler{pool, logger}
}
