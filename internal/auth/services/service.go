package services

import "github.com/anchoranger/harbour/internal/infrastructure/database"

type AuthService struct {
	Pool *database.Pool
}
