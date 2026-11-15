package handlers

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/gen/harbour/notification/v1/notificationv1connect"
	"github.com/anchoranger/harbour/internal/application/notification/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type UserNotificationHandler struct {
	notificationv1connect.UnimplementedUserNotificationServiceHandler

	logger  *otelzap.Logger
	service *services.NotificationService
}

type AdminNotificationHandler struct {
	notificationv1connect.UnimplementedAdminNotificationServiceHandler

	logger  *otelzap.Logger
	service *services.NotificationService
}

func NewUserHandler(pool *database.Pool, logger *otelzap.Logger) *UserNotificationHandler {
	return &UserNotificationHandler{logger: logger, service: services.NewService(pool)}
}

func NewAdminHandler(pool *database.Pool, logger *otelzap.Logger) *AdminNotificationHandler {
	return &AdminNotificationHandler{logger: logger, service: services.NewService(pool)}
}
