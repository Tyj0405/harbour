package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type AuthService struct {
	pool *database.Pool
}

func NewService(pool *database.Pool) *AuthService {
	return &AuthService{pool}
}
