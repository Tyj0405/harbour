package auth

import (
	"context"

	"github.com/alexedwards/scs/v2"
)

const userAuthString = "User"
const twoFactorString = "TwoFactor"

type AuthenticationMethod string

const (
	AuthenticationMethodEmail            AuthenticationMethod = "email"
	AuthenticationMethodTenant           AuthenticationMethod = "tenant"
	AuthenticationMethodSmsCode          AuthenticationMethod = "sms_code"
	AuthenticationMethodEmailCode        AuthenticationMethod = "email_code"
	AuthenticationMethodAuthenticatorApp AuthenticationMethod = "authenticator_app"
	AuthenticationMethodSingleUseCode    AuthenticationMethod = "single_use_code"
)

type UserAuthContext struct {
	UserID int64
}

type TwoFactorContext struct {
	UserID int64
	Method AuthenticationMethod
}

type SessionManager struct {
	session *scs.SessionManager
}

func (s *SessionManager) ResetTwoFactorContext(ctx context.Context) {
	s.session.Remove(ctx, twoFactorString)
}

func (s *SessionManager) SetTwoFactorContext(ctx context.Context, twoFactorContext *TwoFactorContext) {
	s.session.Put(ctx, twoFactorString, *twoFactorContext)
}

func (s *SessionManager) Login(ctx context.Context, authContext *UserAuthContext, rememberMe bool) error {
	err := s.session.RenewToken(ctx)
	if err != nil {
		return err
	}

	s.ResetTwoFactorContext(ctx)
	s.session.RememberMe(ctx, rememberMe)
	s.session.Put(ctx, userAuthString, *authContext)
	return nil
}

func (s *SessionManager) Logout(ctx context.Context) error {
	err := s.session.RenewToken(ctx)
	if err != nil {
		return err
	}
	return s.session.Destroy(ctx)
}

func (s *SessionManager) GetTwoFactorContext(ctx context.Context) *TwoFactorContext {
	tmp, ok := s.session.Get(ctx, twoFactorString).(TwoFactorContext)
	if ok {
		return &tmp
	}
	return nil
}

func (s *SessionManager) GetLoginContext(ctx context.Context) *UserAuthContext {
	tmp, ok := s.session.Get(ctx, userAuthString).(UserAuthContext)
	if ok {
		return &tmp
	}
	return nil
}
