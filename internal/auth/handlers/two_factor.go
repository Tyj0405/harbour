package handlers

import (
	"context"

	"connectrpc.com/connect"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
)

func (s *AuthHandler) SendSmsCode(ctx context.Context, req *authv1.SendSmsCodeRequest) (*authv1.SendSmsCodeResponse, error) {
	err := s.service.SendSmsCode(ctx, req.PhoneNumber)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return &authv1.SendSmsCodeResponse{}, nil
}

func (s *AuthHandler) SendEmailCode(ctx context.Context, req *authv1.SendEmailCodeRequest) (*authv1.SendEmailCodeResponse, error) {
	err := s.service.SendEmailCode(ctx, req.Email)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return &authv1.SendEmailCodeResponse{}, nil
}

func (s *AuthHandler) GetTwoFactor(ctx context.Context, _ *authv1.GetTwoFactorRequest) (*authv1.GetTwoFactorResponse, error) {
	twoFactorContext := s.auth.GetTwoFactorContext(ctx)
	if twoFactorContext == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	}

	methods, err := s.service.GetTwoFactorMethods(ctx, twoFactorContext.UserID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return methods, nil
}
