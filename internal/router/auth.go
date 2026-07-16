package router

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/alexedwards/argon2id"
	"github.com/alexedwards/scs/v2"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/model"
	"gorm.io/gorm"
)

type AuthServiceServer struct {
	Db      *gorm.DB
	Session *scs.SessionManager
}

const userIdString = "UserId"
const twoFactorUserIdString = "TwoFactorUserId"

func (s *AuthServiceServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	var (
		user  *model.User
		match bool
	)

	// TODO: refactor
	if email := req.GetEmail(); email != nil {
		emailAuth, err := gorm.G[model.EmailPasswordAuthentication](s.Db).
			Preload("User.User", nil).
			Where(model.User{Email: &email.Email}).
			First(ctx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeUnauthenticated, err)
		}
		user = &emailAuth.User.User

		match, err = argon2id.ComparePasswordAndHash(email.Password, *user.HashedPassword)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	} else if username := req.GetUsername(); username != nil {
		userAuth, err := gorm.G[model.EmailPasswordAuthentication](s.Db).
			Preload("User.User", nil).
			Where(model.User{Username: username.Username, TenantID: uint(username.TenantId)}).
			First(ctx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeUnauthenticated, err)
		}
		user = &userAuth.User.User

		match, err = argon2id.ComparePasswordAndHash(username.Password, *user.HashedPassword)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	} else if smsCode := req.GetSmsCode(); smsCode != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	} else if emailCode := req.GetEmailCode(); emailCode != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	} else if authenticatorApp := req.GetAuthenticatorApp(); authenticatorApp != nil {
		if !s.Session.Exists(ctx, twoFactorUserIdString) {
			return nil, connect.NewError(connect.CodeUnauthenticated, nil)
		}

		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	} else if singleUseCode := req.GetSingleUseCode(); singleUseCode != nil {
		if !s.Session.Exists(ctx, twoFactorUserIdString) {
			return nil, connect.NewError(connect.CodeUnauthenticated, nil)
		}

		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	} else {
		return nil, connect.NewError(connect.CodeInvalidArgument, nil)
	}

	if !match {
		return nil, connect.NewError(connect.CodeUnauthenticated, nil)
	}

	if user.Need2FA {
		if !s.Session.Exists(ctx, twoFactorUserIdString) {
			s.Session.Put(ctx, twoFactorUserIdString, user.ID)
			return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_TWO_FACTOR}, nil
		}

		if user.ID != uint(s.Session.GetInt(ctx, twoFactorUserIdString)) {
			return nil, connect.NewError(connect.CodeUnauthenticated, nil)
		}
	}

	err := s.Session.RenewToken(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.Session.RememberMe(ctx, req.RememberMe)
	s.Session.Remove(ctx, twoFactorUserIdString)
	s.Session.Put(ctx, userIdString, user.ID)

	return &authv1.LoginResponse{Status: authv1.LoginResponse_LOGIN_STATUS_SUCCESS}, nil
}

func (s *AuthServiceServer) SendSmsCode(ctx context.Context, req *authv1.SendSmsCodeRequest) (*authv1.SendSmsCodeResponse, error) {
	return &authv1.SendSmsCodeResponse{}, nil
}

func (s *AuthServiceServer) SendEmailCode(ctx context.Context, req *authv1.SendEmailCodeRequest) (*authv1.SendEmailCodeResponse, error) {
	return &authv1.SendEmailCodeResponse{}, nil
}

func (s *AuthServiceServer) GetTwoFactor(ctx context.Context, req *authv1.GetTwoFactorRequest) (*authv1.GetTwoFactorResponse, error) {
	return &authv1.GetTwoFactorResponse{
		Sms:              nil,
		Email:            nil,
		AuthenticatorApp: false,
		SingleUseCode:    false,
	}, nil
}

func (s *AuthServiceServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	err := s.Session.RenewToken(ctx)
	if err != nil {
		return nil, err
	}
	err = s.Session.Destroy(ctx)
	if err != nil {
		return nil, err
	}

	return &authv1.LogoutResponse{}, nil
}
