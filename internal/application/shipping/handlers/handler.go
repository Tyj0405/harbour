package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/shipping/list/v1/listv1connect"
	"github.com/anchoranger/harbour/internal/application/shipping/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type ShippingListHandler struct {
	listv1connect.UnimplementedShippingListServiceHandler
	logger  *otelzap.Logger
	service *services.ShippingListService
}

func NewListHandler(pool *database.Pool, logger *otelzap.Logger) *ShippingListHandler {
	return &ShippingListHandler{logger: logger, service: services.NewListService(pool)}
}
