package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type NotificationService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *NotificationService {
	return &NotificationService{pool: pool}
}
