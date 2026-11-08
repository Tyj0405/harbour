package auth

import "context"

const userAuthKey = "User"
const twoFactorKey = "TwoFactor"

type UserAuthContext struct {
	UserID int64
}

type TwoFactorContext struct {
	UserID int64
	Method AuthenticationMethod
}

type AuthenticationMethod string

const (
	AuthenticationMethodEmail            AuthenticationMethod = "email"
	AuthenticationMethodTenant           AuthenticationMethod = "tenant"
	AuthenticationMethodSmsCode          AuthenticationMethod = "sms_code"
	AuthenticationMethodEmailCode        AuthenticationMethod = "email_code"
	AuthenticationMethodAuthenticatorApp AuthenticationMethod = "authenticator_app"
	AuthenticationMethodSingleUseCode    AuthenticationMethod = "single_use_code"
)

func (s *AuthManager) ResetTwoFactorContext(ctx context.Context) {
	s.Session.Remove(ctx, twoFactorKey)
}

func (s *AuthManager) SetTwoFactorContext(ctx context.Context, twoFactorContext *TwoFactorContext) {
	s.Session.Put(ctx, twoFactorKey, *twoFactorContext)
}

func (s *AuthManager) Login(ctx context.Context, authContext *UserAuthContext, rememberMe bool) error {
	err := s.Session.RenewToken(ctx)
	if err != nil {
		return err
	}

	s.ResetTwoFactorContext(ctx)
	s.Session.RememberMe(ctx, rememberMe)
	s.Session.Put(ctx, userAuthKey, *authContext)
	return nil
}

func (s *AuthManager) Logout(ctx context.Context) error {
	err := s.Session.RenewToken(ctx)
	if err != nil {
		return err
	}
	return s.Session.Destroy(ctx)
}

func (s *AuthManager) GetTwoFactorContext(ctx context.Context) *TwoFactorContext {
	tmp, ok := s.Session.Get(ctx, twoFactorKey).(TwoFactorContext)
	if ok {
		return &tmp
	}
	return nil
}

func (s *AuthManager) GetLoginContext(ctx context.Context) *UserAuthContext {
	tmp, ok := s.Session.Get(ctx, userAuthKey).(UserAuthContext)
	if ok {
		return &tmp
	}
	return nil
}
