package auth

import (
	"context"
	"errors"

	"github.com/alexedwards/argon2id"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/model"
	"gorm.io/gorm"
)

type UserAuthContext struct {
	UserID uint
}

type TwoFactorContext struct {
	UserID uint
	Method AuthenticationMethod
}

type AuthenticationTwoFactorRequiredErr struct {
	Context TwoFactorContext
}

func (e *AuthenticationTwoFactorRequiredErr) Error() string {
	return "Alternative authentication method required"
}

type AuthenticationFailedErr struct{}

func (e *AuthenticationFailedErr) Error() string {
	return "Failed to authenticate"
}

type AuthenticationRepeatedMethodErr struct{}

func (e *AuthenticationRepeatedMethodErr) Error() string {
	return "Cannot use the same method for multifactor authentication"
}

type AuthenticationMismatchedTwoFactorContext struct {
	NewContext TwoFactorContext
}

func (e *AuthenticationMismatchedTwoFactorContext) Error() string {
	return "User's multifactor context is mismatched with the selected two factor authentication result."
}

type LoginService struct {
	Db *gorm.DB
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

func authPassword(password string, hashedPassword string) error {
	match, err := argon2id.ComparePasswordAndHash(password, hashedPassword)
	if err != nil {
		return err
	}

	if !match {
		return &AuthenticationFailedErr{}
	}
	return nil
}

func requireTwoFactor(context *TwoFactorContext, userID uint, method AuthenticationMethod) error {
	if context == nil {
		return &AuthenticationTwoFactorRequiredErr{TwoFactorContext{userID, method}}
	}

	if userID != context.UserID {
		return &AuthenticationMismatchedTwoFactorContext{TwoFactorContext{userID, method}}
	}
	return nil
}

func (s *LoginService) LoginWithEmailPassword(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailPasswordLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodEmail {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	auth, err := gorm.G[model.EmailPasswordAuthentication](s.Db).
		Preload("User", nil).
		Where(model.User{Email: &credentials.Email}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	err = authPassword(credentials.Password, *auth.User.HashedPassword)
	if err != nil {
		return nil, err
	}

	if auth.User.Need2FA {
		err = requireTwoFactor(twoFactorContext, auth.User.ID, AuthenticationMethodEmail)
		if err != nil {
			return nil, err
		}
	}

	return &UserAuthContext{auth.User.ID}, nil
}

func (s *LoginService) LoginWithTenantUsername(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_TenantUsernamePasswordLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodTenant {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	auth, err := gorm.G[model.EmailPasswordAuthentication](s.Db).
		Preload("User.User", nil).
		Where(model.User{Username: credentials.Username, TenantID: uint(credentials.TenantId)}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	err = authPassword(credentials.Password, *auth.User.HashedPassword)
	if err != nil {
		return nil, err
	}

	if auth.User.Need2FA {
		err = requireTwoFactor(twoFactorContext, auth.User.ID, AuthenticationMethodTenant)
		if err != nil {
			return nil, err
		}
	}

	return &UserAuthContext{auth.User.ID}, nil
}

func (s *LoginService) LoginWithSmsCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_SMSCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodSmsCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	return &UserAuthContext{auth.User.UserID}, nil
}

func (s *LoginService) LoginWithEmailCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodEmailCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	return &UserAuthContext{auth.User.UserID}, nil
}

func (s *LoginService) AuthenticateWithAuthenticatorApp(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_AuthenticatorAppLogin) (*UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == AuthenticationMethodAuthenticatorApp {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	return &UserAuthContext{auth.User.UserID}, nil
}

func (s *LoginService) AuthenticateWithSingleUseCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_SingeUseCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == AuthenticationMethodSingleUseCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	return &UserAuthContext{auth.User.UserID}, nil
}

func (s *LoginService) Logout(_ context.Context, _ *UserAuthContext) error {
	// for future use when action is done after log out like clearing session or logging
	return nil
}
