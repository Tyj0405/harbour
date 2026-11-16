package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/notification"

	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type IncidentHandler struct {
	logger  *otelzap.Logger
	service *services.IncidentService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, notificationDispatcher *notification.NotificationDispatch) *IncidentHandler {
	return &IncidentHandler{logger: logger, service: services.NewService(pool, notificationDispatcher)}
}
