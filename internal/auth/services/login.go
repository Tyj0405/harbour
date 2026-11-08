package services

import (
	"context"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/anchoranger/harbour/gen/dbsqlc"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"
)

type LoginService struct {
	Db *database.Pool
}

func (s *LoginService) LoginWithEmailPassword(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_EmailPasswordLogin) (*auth.UserAuthContext, error) {
	const authMethod = auth.AuthenticationMethodEmail

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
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
		return nil, &auth.AuthenticationFailedErr{}
	}

	match, err := argon2id.ComparePasswordAndHash(credentials.Password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, &auth.AuthenticationFailedErr{}
	}

	if user.TwoFactorRequired {
		if twoFactorContext == nil {
			return nil, &auth.AuthenticationTwoFactorRequiredErr{Context: auth.TwoFactorContext{UserID: user.ID, Method: authMethod}}
		}

		if twoFactorContext.UserID != user.ID {
			return nil, &auth.AuthenticationMismatchedTwoFactorContext{NewContext: auth.TwoFactorContext{UserID: user.ID, Method: authMethod}}
		}
	}

	return &auth.UserAuthContext{UserID: user.ID}, nil
}

func (s *LoginService) LoginWithTenantUsername(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_TenantUsernamePasswordLogin) (*auth.UserAuthContext, error) {
	const authMethod = auth.AuthenticationMethodTenant

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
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
		return nil, &auth.AuthenticationFailedErr{}
	}

	match, err := argon2id.ComparePasswordAndHash(credentials.Password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, &auth.AuthenticationFailedErr{}
	}

	if user.TwoFactorRequired {
		if twoFactorContext == nil {
			return nil, &auth.AuthenticationTwoFactorRequiredErr{Context: auth.TwoFactorContext{UserID: user.ID, Method: authMethod}}
		}

		if twoFactorContext.UserID != user.ID {
			return nil, &auth.AuthenticationMismatchedTwoFactorContext{NewContext: auth.TwoFactorContext{UserID: user.ID, Method: authMethod}}
		}
	}

	return &auth.UserAuthContext{UserID: user.ID}, nil
}

func (s *LoginService) LoginWithSmsCode(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_SMSCodeLogin) (*auth.UserAuthContext, error) {
	const authMethod = auth.AuthenticationMethodSmsCode

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByPhoneNumber(ctx, &credentials.PhoneNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &auth.AuthenticationFailedErr{}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.SmsCode == 0 {
		return nil, &auth.AuthenticationFailedErr{}
	}

	has, err := queries.UseOneTimeCode(ctx, &dbsqlc.UseOneTimeCodeParams{UserID: user.ID, Code: credentials.Code, ExpireAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &auth.AuthenticationFailedErr{}
	}

	return &auth.UserAuthContext{UserID: user.ID}, nil
}

func (s *LoginService) LoginWithEmailCode(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_EmailCodeLogin) (*auth.UserAuthContext, error) {
	const authMethod = auth.AuthenticationMethodEmailCode

	if twoFactorContext != nil && twoFactorContext.Method == authMethod {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByEmail(ctx, &credentials.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &auth.AuthenticationFailedErr{}
	}

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
	if errors.Is(err, pgx.ErrNoRows) || authMethods.EmailCode == 0 {
		return nil, &auth.AuthenticationFailedErr{}
	}

	has, err := queries.UseOneTimeCode(ctx, &dbsqlc.UseOneTimeCodeParams{UserID: user.ID, Code: credentials.Code, ExpireAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &auth.AuthenticationFailedErr{}
	}

	return &auth.UserAuthContext{UserID: user.ID}, nil
}

func (s *LoginService) AuthenticateWithAuthenticatorApp(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_AuthenticatorAppLogin) (*auth.UserAuthContext, error) {
	const authMethod = auth.AuthenticationMethodAuthenticatorApp

	if twoFactorContext == nil {
		return nil, &auth.AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == authMethod {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	authenticatorApp, err := queries.GetUserAuthenticatorApp(ctx, twoFactorContext.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &auth.AuthenticationFailedErr{}
	}

	match := totp.Validate(credentials.Code, authenticatorApp.Secret)
	if !match {
		return nil, &auth.AuthenticationFailedErr{}
	}

	return &auth.UserAuthContext{UserID: twoFactorContext.UserID}, nil
}

func (s *LoginService) AuthenticateWithSingleUseCode(ctx context.Context, twoFactorContext *auth.TwoFactorContext, credentials *authv1.LoginRequest_SingeUseCodeLogin) (*auth.UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &auth.AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == auth.AuthenticationMethodSingleUseCode {
		return nil, &auth.AuthenticationRepeatedMethodErr{}
	}

	queries := dbsqlc.New(s.Db)

	has, err := queries.UseBackupCode(ctx, &dbsqlc.UseBackupCodeParams{UserID: twoFactorContext.UserID, Code: credentials.Code})
	if err != nil {
		return nil, err
	}
	if has == 0 {
		return nil, &auth.AuthenticationFailedErr{}
	}

	return &auth.UserAuthContext{UserID: twoFactorContext.UserID}, nil
}

func (s *LoginService) Logout(_ context.Context, _ *auth.UserAuthContext) error {
	// for future use when action is done after log out like clearing session or logging
	return nil
}
