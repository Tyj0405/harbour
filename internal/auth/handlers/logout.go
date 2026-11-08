package handlers

import (
	"context"

	"connectrpc.com/connect"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
)

func (s *AuthHandler) Logout(ctx context.Context, _ *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	authContext := s.auth.GetLoginContext(ctx)

	err := s.auth.Logout(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	_ = s.service.Logout(ctx, authContext)

	return &authv1.LogoutResponse{}, nil
}
