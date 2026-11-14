package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type TaskService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *TaskService {
	return &TaskService{pool: pool}
}
