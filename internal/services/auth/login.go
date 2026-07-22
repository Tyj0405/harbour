package auth

import (
	"context"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/dbsqlc"
	"github.com/jackc/pgx/v5"
)

type UserAuthContext struct {
	UserID int64
}

type TwoFactorContext struct {
	UserID int64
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
	Db *pgx.Conn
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

func (s *LoginService) LoginWithEmailPassword(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailPasswordLogin) (*UserAuthContext, error) {
	const authMethod = AuthenticationMethodEmail

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByEmail(ctx, &credentials.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		user = &dbsqlc.User{ID: 0, HashedPassword: nil}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.EmailPassword == 0 {
		user = &dbsqlc.User{ID: 0, HashedPassword: nil}
	}

	if user.HashedPassword == nil {
		_, _ = argon2id.ComparePasswordAndHash(credentials.Password, "")
		return nil, &AuthenticationFailedErr{}
	}

	match, err := argon2id.ComparePasswordAndHash(credentials.Password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, &AuthenticationFailedErr{}
	}

	if user.TwoFactorRequired {
		if twoFactorContext == nil {
			return nil, &AuthenticationTwoFactorRequiredErr{TwoFactorContext{user.ID, authMethod}}
		}

		if twoFactorContext.UserID != user.ID {
			return nil, &AuthenticationMismatchedTwoFactorContext{TwoFactorContext{user.ID, authMethod}}
		}
	}

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) LoginWithTenantUsername(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_TenantUsernamePasswordLogin) (*UserAuthContext, error) {
	const authMethod = AuthenticationMethodTenant

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByUsername(ctx, credentials.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		user = &dbsqlc.User{ID: 0, HashedPassword: nil}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.UsernamePassword == 0 {
		user = &dbsqlc.User{ID: 0, HashedPassword: nil}
	}

	if user.HashedPassword == nil {
		_, _ = argon2id.ComparePasswordAndHash(credentials.Password, "")
		return nil, &AuthenticationFailedErr{}
	}

	match, err := argon2id.ComparePasswordAndHash(credentials.Password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, &AuthenticationFailedErr{}
	}

	if user.TwoFactorRequired {
		if twoFactorContext == nil {
			return nil, &AuthenticationTwoFactorRequiredErr{TwoFactorContext{user.ID, authMethod}}
		}

		if twoFactorContext.UserID != user.ID {
			return nil, &AuthenticationMismatchedTwoFactorContext{TwoFactorContext{user.ID, authMethod}}
		}
	}

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) LoginWithSmsCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_SMSCodeLogin) (*UserAuthContext, error) {
	const authMethod = AuthenticationMethodSmsCode

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByPhoneNumber(ctx, &credentials.PhoneNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &AuthenticationFailedErr{}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.SmsCode == 0 {
		return nil, &AuthenticationFailedErr{}
	}

	has, err := queries.UseOneTimeCode(ctx, &dbsqlc.UseOneTimeCodeParams{UserID: user.ID, Code: credentials.Code, ExpireAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &AuthenticationFailedErr{}
	}

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) LoginWithEmailCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailCodeLogin) (*UserAuthContext, error) {
	const authMethod = AuthenticationMethodEmailCode

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByEmail(ctx, &credentials.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &AuthenticationFailedErr{}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.EmailCode == 0 {
		return nil, &AuthenticationFailedErr{}
	}

	has, err := queries.UseOneTimeCode(ctx, &dbsqlc.UseOneTimeCodeParams{UserID: user.ID, Code: credentials.Code, ExpireAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &AuthenticationFailedErr{}
	}

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) AuthenticateWithAuthenticatorApp(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_AuthenticatorAppLogin) (*UserAuthContext, error) {
	const authMethod = AuthenticationMethodAuthenticatorApp

	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == authMethod {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	authenticatorApp, err := queries.GetUserAuthenticatorApp(ctx, twoFactorContext.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &AuthenticationFailedErr{}
	}

	// TODO: use totp libraries

	return &UserAuthContext{twoFactorContext.UserID}, nil
}

func (s *LoginService) AuthenticateWithSingleUseCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_SingeUseCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == AuthenticationMethodSingleUseCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	has, err := queries.UseBackupCode(ctx, &dbsqlc.UseBackupCodeParams{UserID: twoFactorContext.UserID, Code: credentials.Code})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &AuthenticationFailedErr{}
	}

	return &UserAuthContext{twoFactorContext.UserID}, nil
}

func (s *LoginService) Logout(_ context.Context, _ *UserAuthContext) error {
	// for future use when action is done after log out like clearing session or logging
	return nil
}
