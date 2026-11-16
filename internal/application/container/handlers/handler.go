package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/container/v1/containerv1connect"
	"github.com/anchoranger/harbour/internal/application/container/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type ContainerHandler struct {
	containerv1connect.UnimplementedContainerServiceHandler

	logger  *otelzap.Logger
	service *services.ContainerService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *ContainerHandler {
	return &ContainerHandler{logger: logger, service: services.NewService(pool)}
}
