package services

import (
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/notification"
)

type IncidentService struct {
	pool                 *database.Pool
	notificationDispatch *notification.NotificationDispatch
}

func NewService(pool *database.Pool, notificationDispatch *notification.NotificationDispatch) *IncidentService {
	return &IncidentService{pool: pool, notificationDispatch: notificationDispatch}
}
