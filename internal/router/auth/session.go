package auth

import (
	"context"

	"github.com/alexedwards/scs/v2"
	"github.com/anchoranger/harbour/internal/services/auth"
)

const userAuthString = "User"
const twoFactorString = "TwoFactor"

type SessionHelper struct {
	session *scs.SessionManager
}

func (s *SessionHelper) ResetTwoFactorContext(ctx context.Context) {
	s.session.Remove(ctx, twoFactorString)
}

func (s *SessionHelper) SetTwoFactorContext(ctx context.Context, twoFactorContext *auth.TwoFactorContext) {
	s.session.Put(ctx, twoFactorString, *twoFactorContext)
}

func (s *SessionHelper) Login(ctx context.Context, authContext *auth.UserAuthContext, rememberMe bool) error {
	err := s.session.RenewToken(ctx)
	if err != nil {
		return err
	}

	s.ResetTwoFactorContext(ctx)
	s.session.RememberMe(ctx, rememberMe)
	s.session.Put(ctx, userAuthString, *authContext)
	return nil
}

func (s *SessionHelper) Logout(ctx context.Context) error {
	err := s.session.RenewToken(ctx)
	if err != nil {
		return err
	}
	return s.session.Destroy(ctx)
}

func (s *SessionHelper) GetTwoFactorContext(ctx context.Context) *auth.TwoFactorContext {
	tmp, ok := s.session.Get(ctx, twoFactorString).(auth.TwoFactorContext)
	if ok {
		return &tmp
	}
	return nil
}

func (s *SessionHelper) GetLoginContext(ctx context.Context) *auth.UserAuthContext {
	tmp, ok := s.session.Get(ctx, userAuthString).(auth.UserAuthContext)
	if ok {
		return &tmp
	}
	return nil
}
