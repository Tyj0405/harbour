package handlers

import (
	"context"

	"connectrpc.com/connect"
	"github.com/alexedwards/scs/v2"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/auth/services"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type ServiceHandler struct {
	session          *auth.SessionManager
	loginService     *services.LoginService
	twoFactorService *services.TwoFactorService
}

func NewServiceHandler(db *database.Pool, session *scs.SessionManager) *ServiceHandler {
	return &ServiceHandler{
		session:          &auth.SessionManager{Session: session},
		loginService:     &services.LoginService{Db: db},
		twoFactorService: &services.TwoFactorService{Db: db},
	}
}

func (s *ServiceHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	twoFactorContext := s.session.GetTwoFactorContext(ctx)

	var (
		authContext *auth.UserAuthContext
		err         error
	)
	switch method := req.Method.(type) {
	case *authv1.LoginRequest_Email:
		authContext, err = s.loginService.LoginWithEmailPassword(ctx, twoFactorContext, method.Email)
	case *authv1.LoginRequest_Username:
		authContext, err = s.loginService.LoginWithTenantUsername(ctx, twoFactorContext, method.Username)
	// For now, all the methods below will NOT need 2FA
	case *authv1.LoginRequest_SmsCode:
		authContext, err = s.loginService.LoginWithSmsCode(ctx, twoFactorContext, method.SmsCode)
	case *authv1.LoginRequest_EmailCode:
		authContext, err = s.loginService.LoginWithEmailCode(ctx, twoFactorContext, method.EmailCode)
	case *authv1.LoginRequest_AuthenticatorApp:
		authContext, err = s.loginService.AuthenticateWithAuthenticatorApp(ctx, twoFactorContext, method.AuthenticatorApp)
	case *authv1.LoginRequest_SingleUseCode:
		authContext, err = s.loginService.AuthenticateWithSingleUseCode(ctx, twoFactorContext, method.SingleUseCode)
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
		s.session.SetTwoFactorContext(ctx, &err.Context)
		return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_TWO_FACTOR}, connect.NewError(connect.CodeUnauthenticated, err)
	default:
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	err = s.session.Login(ctx, authContext, req.RememberMe)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_SUCCESS}, nil
}

func (s *ServiceHandler) SendSmsCode(ctx context.Context, req *authv1.SendSmsCodeRequest) (*authv1.SendSmsCodeResponse, error) {
	err := s.twoFactorService.SendSmsCode(ctx, req.PhoneNumber)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return &authv1.SendSmsCodeResponse{}, nil
}

func (s *ServiceHandler) SendEmailCode(ctx context.Context, req *authv1.SendEmailCodeRequest) (*authv1.SendEmailCodeResponse, error) {
	err := s.twoFactorService.SendEmailCode(ctx, req.Email)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return &authv1.SendEmailCodeResponse{}, nil
}

func (s *ServiceHandler) GetTwoFactor(ctx context.Context, _ *authv1.GetTwoFactorRequest) (*authv1.GetTwoFactorResponse, error) {
	twoFactorContext := s.session.GetTwoFactorContext(ctx)
	if twoFactorContext == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	}

	methods, err := s.twoFactorService.GetTwoFactorMethods(ctx, twoFactorContext.UserID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return methods, nil
}

func (s *ServiceHandler) Logout(ctx context.Context, _ *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	authContext := s.session.GetLoginContext(ctx)

	err := s.session.Logout(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	_ = s.loginService.Logout(ctx, authContext)

	return &authv1.LogoutResponse{}, nil
}
