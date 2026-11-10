package handlers

import (
	"context"
	"errors"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/application/auth/services"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *AuthHandler) SendSmsCode(ctx context.Context, req *authv1.SendSmsCodeRequest) (*authv1.SendSmsCodeResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateTwoFactor) {
		return nil, common.NewUnauthenticatedError()
	}
	userClaims, _ := claims.FromContext(ctx)

	err := s.service.SendSmsCode(ctx, userClaims.TenantId, req.PhoneNumber)
	if err != nil {
		return nil, common.NewInternalError()
	}

	return &authv1.SendSmsCodeResponse{}, nil
}

func (s *AuthHandler) SendEmailCode(ctx context.Context, req *authv1.SendEmailCodeRequest) (*authv1.SendEmailCodeResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateTwoFactor) {
		return nil, common.NewUnauthenticatedError()
	}
	userClaims, _ := claims.FromContext(ctx)

	err := s.service.SendEmailCode(ctx, userClaims.TenantId, req.Email)
	if err != nil {
		return nil, common.NewInternalError()
	}

	return &authv1.SendEmailCodeResponse{}, nil
}

func (s *AuthHandler) GetTwoFactor(ctx context.Context, _ *authv1.GetTwoFactorRequest) (*authv1.GetTwoFactorResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateTwoFactor) {
		return nil, common.NewUnauthenticatedError()
	}
	userClaims, _ := claims.FromContext(ctx)

	methods, err := s.service.GetTwoFactorMethods(ctx, userClaims.TenantId, userClaims.UserId)
	if err != nil {
		return nil, common.NewInternalError()
	}

	return methods, nil
}

func (s *AuthHandler) SubmitTwoFactor(ctx context.Context, req *authv1.SubmitTwoFactorRequest) (*authv1.SubmitTwoFactorResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateTwoFactor) {
		return nil, common.NewUnauthenticatedError()
	}
	twoFactorClaims, _ := claims.FromContext(ctx)

	var userClaims *auth.UserClaims
	var err error
	switch req.Method.(type) {
	case *authv1.SubmitTwoFactorRequest_Email:
		userClaims, err = s.service.AuthenticateWithEmailCode(ctx, twoFactorClaims.TenantId, req.GetEmail().Email, req.GetEmail().Code)
	case *authv1.SubmitTwoFactorRequest_Sms:
		userClaims, err = s.service.AuthenticateWithSmsCode(ctx, twoFactorClaims.TenantId, req.GetSms().PhoneNumber, req.GetSms().Code)
	case *authv1.SubmitTwoFactorRequest_Totp:
		userClaims, err = s.service.AuthenticateWithAuthenticatorApp(ctx, twoFactorClaims.TenantId, twoFactorClaims.UserId, req.GetTotp().Code)
	case *authv1.SubmitTwoFactorRequest_SingleUse:
		userClaims, err = s.service.AuthenticateWithSingleUseCode(ctx, twoFactorClaims.TenantId, twoFactorClaims.UserId, req.GetSingleUse().Code)
	}

	if err != nil {
		if errors.Is(err, services.AuthenticationFailedErr) {
			return nil, common.NewUnauthenticatedError()
		}

		return nil, common.NewInternalError()
	}

	if userClaims == nil {
		return nil, common.NewUnauthenticatedError()
	}

	access, refresh, err := s.authManager.Generate(ctx, *userClaims)
	if err != nil {
		return nil, common.NewInternalError()
	}

	_ = s.authManager.Logout(ctx, nil)
	return &authv1.SubmitTwoFactorResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
