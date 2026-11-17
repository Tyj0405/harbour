package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type ContainerService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *ContainerService {
	return &ContainerService{pool: pool}
}
