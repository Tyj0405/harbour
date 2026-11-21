package report

import (
	"github.com/anchoranger/harbour/gen/harbour/report/v1/reportv1connect"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type Handler struct {
	reportv1connect.UnimplementedReportServiceHandler
	pool   *database.Pool
	logger *otelzap.Logger
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *Handler {
	return &Handler{pool: pool, logger: logger}
}
