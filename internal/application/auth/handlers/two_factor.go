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

func (s *AuthHandler) SendSmsCode(ctx context.Context, req *authv1.SendSmsCodeRequest) (*authv1.SendSmsCodeResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateTwoFactor) {
		return nil, common.ErrUnauthenticated
	}

	err := s.service.SendSmsCode(ctx, userContext.TenantId, req.PhoneNumber)
	if err != nil {
		return nil, common.ErrInternal
	}

	return &authv1.SendSmsCodeResponse{}, nil
}

func (s *AuthHandler) SendEmailCode(ctx context.Context, req *authv1.SendEmailCodeRequest) (*authv1.SendEmailCodeResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateTwoFactor) {
		return nil, common.ErrUnauthenticated
	}

	err := s.service.SendEmailCode(ctx, userContext.TenantId, req.Email)
	if err != nil {
		return nil, common.ErrInternal
	}

	return &authv1.SendEmailCodeResponse{}, nil
}

func (s *AuthHandler) GetTwoFactor(ctx context.Context, _ *authv1.GetTwoFactorRequest) (*authv1.GetTwoFactorResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateTwoFactor) {
		return nil, common.ErrUnauthenticated
	}

	methods, err := s.service.GetTwoFactorMethods(ctx, userContext.TenantId, userContext.UserId)
	if err != nil {
		return nil, common.ErrInternal
	}

	return methods, nil
}

func (s *AuthHandler) SubmitTwoFactor(ctx context.Context, req *authv1.SubmitTwoFactorRequest) (*authv1.SubmitTwoFactorResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateTwoFactor) {
		return nil, common.ErrUnauthenticated
	}

	var userClaims *auth.UserClaims
	var err error
	switch req.Method.(type) {
	case *authv1.SubmitTwoFactorRequest_Email:
		userClaims, err = s.service.AuthenticateWithEmailCode(ctx, userContext.TenantId, req.GetEmail().Email, req.GetEmail().Code)
	case *authv1.SubmitTwoFactorRequest_Sms:
		userClaims, err = s.service.AuthenticateWithSmsCode(ctx, userContext.TenantId, req.GetSms().PhoneNumber, req.GetSms().Code)
	case *authv1.SubmitTwoFactorRequest_Totp:
		userClaims, err = s.service.AuthenticateWithAuthenticatorApp(ctx, userContext.TenantId, userContext.UserId, req.GetTotp().Code)
	case *authv1.SubmitTwoFactorRequest_SingleUse:
		userClaims, err = s.service.AuthenticateWithSingleUseCode(ctx, userContext.TenantId, userContext.UserId, req.GetSingleUse().Code)
	}

	if err != nil {
		if errors.Is(err, services.ErrAuthenticationFailed) {
			return nil, common.ErrUnauthenticated
		}

		return nil, common.ErrInternal
	}

	if userClaims == nil {
		return nil, common.ErrUnauthenticated
	}

	access, refresh, err := s.authManager.Generate(ctx, *userClaims)
	if err != nil {
		return nil, common.ErrInternal
	}

	_ = s.authManager.Logout(ctx, nil)
	return &authv1.SubmitTwoFactorResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
