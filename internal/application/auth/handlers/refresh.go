package handlers

import (
	"context"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *AuthHandler) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	access, refresh, err := s.authManager.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, common.ErrUnauthenticated
	}

	return &authv1.RefreshTokenResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
