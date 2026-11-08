package handlers

import (
	"github.com/anchoranger/harbour/internal/auth/services"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AuthHandler struct {
	auth    *auth.AuthManager
	service *services.AuthService
}

func NewAuthHandler(db *database.Pool, auth *auth.AuthManager) *AuthHandler {
	return &AuthHandler{
		auth:    auth,
		service: &services.AuthService{Db: db},
	}
}
