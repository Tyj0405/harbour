package services

import (
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	notificationservices "github.com/anchoranger/harbour/internal/notification"
)

type TaskService struct {
	pool                 *database.Pool
	notificationDispatch *notificationservices.NotificationDispatch
}

func NewService(pool *database.Pool, notificationDispatch *notificationservices.NotificationDispatch) *TaskService {
	return &TaskService{pool: pool, notificationDispatch: notificationDispatch}
}
