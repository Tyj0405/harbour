package services

import (
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/notification"
)

type ShippingMovementService struct {
	pool                 *database.Pool
	notificationDispatch *notification.NotificationDispatch
}

func NewMovementService(pool *database.Pool, notificationDispatch *notification.NotificationDispatch) *ShippingMovementService {
	return &ShippingMovementService{pool: pool, notificationDispatch: notificationDispatch}
}
