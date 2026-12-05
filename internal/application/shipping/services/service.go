package services

import (
	movementservices "github.com/anchoranger/harbour/internal/application/movement/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/notification"
)

type ShippingListService struct {
	pool     *database.Pool
	movement *movementservices.ShippingMovementService
}

func NewListService(pool *database.Pool) *ShippingListService {
	return &ShippingListService{pool: pool, movement: movementservices.NewMovementService(pool, notification.NewNotificationDispatch())}
}
