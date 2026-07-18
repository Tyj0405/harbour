package auth

import (
	"context"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (s *LoginService) consumeTimeLimitedToken(ctx context.Context, tokens []model.TimeLimitedTwoFactorToken, code string) error {
	for _, token := range tokens {
		if token.Code == code {
			_, err := gorm.G[model.TimeLimitedTwoFactorToken](s.Db).
				Where(&model.TimeLimitedTwoFactorToken{ID: token.ID}).
				Select("Used").
				Updates(ctx, model.TimeLimitedTwoFactorToken{Used: true})
			if err != nil {
				return err
			}

			return nil
		}
	}
	return &AuthenticationFailedErr{}
}

func (s *LoginService) LoginWithEmailPassword(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailPasswordLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodEmail {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	auth, err := gorm.G[model.EmailPasswordAuthentication](s.Db).
		Joins(clause.InnerJoin.Association("User"),
			func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where(model.User{Email: &credentials.Email})
				return nil
			}).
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
		Joins(clause.InnerJoin.Association("User"),
			func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where(model.User{Username: credentials.Username, TenantID: uint(credentials.TenantId)})
				return nil
			}).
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

	auth, err := gorm.G[model.SMSCodeAuthentication](s.Db).
		Where(model.SMSCodeAuthentication{PhoneNumber: credentials.PhoneNumber}).
		Joins(clause.InnerJoin.Association("User"), nil).
		Joins(clause.InnerJoin.Association("User.TimeLimitedToken"),
			func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where("expire_at < ?", time.Now()).
					Where(&model.TimeLimitedTwoFactorToken{Code: credentials.Code, Used: false}, "Used")
				return nil
			}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	err = s.consumeTimeLimitedToken(ctx, auth.User.TimeLimitedToken, credentials.Code)
	if err != nil {
		return nil, err
	}

	return &UserAuthContext{auth.User.ID}, nil
}

func (s *LoginService) LoginWithEmailCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_EmailCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext != nil && twoFactorContext.Method == AuthenticationMethodEmailCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	auth, err := gorm.G[model.EmailCodeAuthentication](s.Db).
		Joins(clause.InnerJoin.Association("User"),
			func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where(model.User{Email: &credentials.Email})
				return nil
			}).
		Joins(clause.InnerJoin.Association("User.TimeLimitedToken"),
			func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where("expire_at < ?", time.Now()).
					Where(&model.TimeLimitedTwoFactorToken{Code: credentials.Code, Used: false}, "Used")
				return nil
			}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	err = s.consumeTimeLimitedToken(ctx, auth.User.TimeLimitedToken, credentials.Code)
	if err != nil {
		return nil, err
	}

	return &UserAuthContext{auth.User.ID}, nil
}

func (s *LoginService) AuthenticateWithAuthenticatorApp(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_AuthenticatorAppLogin) (*UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == AuthenticationMethodAuthenticatorApp {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	user, err := gorm.G[model.User](s.Db).
		Where(&model.User{ID: twoFactorContext.UserID}).
		Joins(clause.InnerJoin.Association("AuthenticatorApp"), nil).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	// TODO: use totp libraries

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) AuthenticateWithSingleUseCode(ctx context.Context, twoFactorContext *TwoFactorContext, credentials *authv1.LoginRequest_SingeUseCodeLogin) (*UserAuthContext, error) {
	if twoFactorContext == nil {
		return nil, &AuthenticationFailedErr{}
	}
	if twoFactorContext.Method == AuthenticationMethodSingleUseCode {
		return nil, &AuthenticationRepeatedMethodErr{}
	}

	user, err := gorm.G[model.User](s.Db).
		Where(&model.User{ID: twoFactorContext.UserID}).
		Joins(clause.InnerJoin.Association("SingleUseCode"), nil).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &AuthenticationFailedErr{}
	}

	for _, code := range user.SingleUseCode {
		if code.Code == credentials.Code {
			_, err := gorm.G[model.SingleUseCodeAuthentication](s.Db).
				Where(model.SingleUseCodeAuthentication{ID: code.ID}).
				Delete(ctx)
			if err != nil {
				return nil, err
			}
		}
	}

	return &UserAuthContext{user.ID}, nil
}

func (s *LoginService) Logout(_ context.Context, _ *UserAuthContext) error {
	// for future use when action is done after log out like clearing session or logging
	return nil
}
