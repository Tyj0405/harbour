package handlers

import (
	"context"
	"errors"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/application/auth/services"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *AuthHandler) AuthenticatedLogin(ctx context.Context, request *authv1.AuthenticatedLoginRequest) (*authv1.AuthenticatedLoginResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	userClaims, err := s.service.LoginWithIdPassword(ctx, userContext.TenantId, userContext.UserId, request.Password)
	if errors.Is(err, services.ErrAuthenticationFailed) {
		return nil, common.ErrUnauthenticated
	}
	if err != nil {
		return nil, common.ErrInternal
	}

	access, refresh, err := s.authManager.Generate(ctx, *userClaims)
	if err != nil {
		return nil, common.ErrInternal
	}

	return &authv1.AuthenticatedLoginResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
