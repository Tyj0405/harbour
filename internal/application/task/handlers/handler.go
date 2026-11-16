package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/notification"

	"github.com/anchoranger/harbour/gen/harbour/task/v1/taskv1connect"
	"github.com/anchoranger/harbour/internal/application/task/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type TaskHandler struct {
	taskv1connect.UnimplementedTaskServiceHandler

	logger  *otelzap.Logger
	service *services.TaskService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, notificationDispatcher *notification.NotificationDispatch) *TaskHandler {
	return &TaskHandler{logger: logger, service: services.NewService(pool, notificationDispatcher)}
}
