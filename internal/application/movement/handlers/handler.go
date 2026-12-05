package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/notification"

	"github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1/movementv1connect"
	"github.com/anchoranger/harbour/internal/application/movement/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type ShippingMovementHandler struct {
	movementv1connect.UnimplementedShippingMovementServiceHandler
	logger  *otelzap.Logger
	service *services.ShippingMovementService
}

func NewMovementHandler(pool *database.Pool, logger *otelzap.Logger, dispatcher *notification.NotificationDispatch) *ShippingMovementHandler {
	return &ShippingMovementHandler{logger: logger, service: services.NewMovementService(pool, dispatcher)}
}
