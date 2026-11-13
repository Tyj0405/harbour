package handlers

import (
	"context"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *AuthHandler) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	access, refresh, err := s.authManager.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, common.ErrUnauthenticated
	}

	return &authv1.RefreshTokenResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
