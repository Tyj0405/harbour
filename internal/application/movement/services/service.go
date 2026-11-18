package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type ShippingMovementService struct {
	pool *database.Pool
}

func NewMovementService(pool *database.Pool) *ShippingMovementService {
	return &ShippingMovementService{pool: pool}
}
