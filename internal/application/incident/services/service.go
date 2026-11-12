package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type IncidentService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *IncidentService {
	return &IncidentService{pool: pool}
}
