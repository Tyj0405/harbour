package services

import (
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/notification"
)

type TaskService struct {
	pool                 *database.Pool
	notificationDispatch *notification.NotificationDispatch
}

func NewService(pool *database.Pool, notificationDispatch *notification.NotificationDispatch) *TaskService {
	return &TaskService{pool: pool, notificationDispatch: notificationDispatch}
}
