package handlers

import (
	"context"

	"connectrpc.com/connect"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/auth"
	authManager "github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	twoFactorContext := s.auth.GetTwoFactorContext(ctx)

	var (
		authContext *authManager.UserAuthContext
		err         error
	)
	switch method := req.Method.(type) {
	case *authv1.LoginRequest_Email:
		authContext, err = s.service.LoginWithEmailPassword(ctx, twoFactorContext, method.Email)
	case *authv1.LoginRequest_Username:
		authContext, err = s.service.LoginWithTenantUsername(ctx, twoFactorContext, method.Username)
	// For now, all the methods below will NOT need 2FA
	case *authv1.LoginRequest_SmsCode:
		authContext, err = s.service.LoginWithSmsCode(ctx, twoFactorContext, method.SmsCode)
	case *authv1.LoginRequest_EmailCode:
		authContext, err = s.service.LoginWithEmailCode(ctx, twoFactorContext, method.EmailCode)
	case *authv1.LoginRequest_AuthenticatorApp:
		authContext, err = s.service.AuthenticateWithAuthenticatorApp(ctx, twoFactorContext, method.AuthenticatorApp)
	case *authv1.LoginRequest_SingleUseCode:
		authContext, err = s.service.AuthenticateWithSingleUseCode(ctx, twoFactorContext, method.SingleUseCode)
	default:
		return nil, connect.NewError(connect.CodeInvalidArgument, nil)
	}

	switch err := err.(type) {
	case nil:
	case *auth.AuthenticationFailedErr:
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	case *auth.AuthenticationRepeatedMethodErr:
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	case *auth.AuthenticationTwoFactorRequiredErr:
		s.auth.SetTwoFactorContext(ctx, &err.Context)
		return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_TWO_FACTOR}, connect.NewError(connect.CodeUnauthenticated, err)
	default:
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	err = s.auth.Login(ctx, authContext, req.RememberMe)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_SUCCESS}, nil
}
