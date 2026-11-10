package services

import (
	"context"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rootmodels "github.com/anchoranger/harbour/gen/dbsqlc/root"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"
)

func (s *AuthService) AuthenticateWithUsernamePassword(ctx context.Context, tenantIdentifier string, username string, password string) (*auth.UserClaims, error) {
	tenant, err := s.Pool.WithRootSchema(ctx, func(ctx context.Context, tx pgx.Tx) (*rootmodels.Tenant, error) {
		queries := rootmodels.New(tx)

		return queries.GetTenantByIdentifier(ctx, tenantIdentifier)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, AuthenticationFailedErr
		}

		return nil, err
	}

	user, err := s.Pool.WithTenantSchema(ctx, tenant.ID, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByUsername(ctx, username)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				user, err = queries.GetUserByEmail(ctx, &username)

				if err != nil {
					if errors.Is(err, pgx.ErrNoRows) {
						user = &models.User{ID: 0, HashedPassword: nil}
					} else {
						return nil, err
					}
				}
			} else {
				return nil, err
			}
		}

		authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				user = &models.User{ID: 0, HashedPassword: nil}
			} else {
				return nil, err
			}
		}
		if authMethods.EmailPassword == 0 {
			user = &models.User{ID: 0, HashedPassword: nil}
		}

		return user, nil
	})
	if err != nil {
		return nil, err
	}

	if user.HashedPassword == nil {
		_, _ = argon2id.ComparePasswordAndHash(password, "")
		return nil, AuthenticationFailedErr
	}

	match, err := argon2id.ComparePasswordAndHash(password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, AuthenticationFailedErr
	}

	if user.TwoFactorRequired {
		return &auth.UserClaims{
			TenantId:            tenant.ID,
			UserId:              user.ID,
			JwtVersion:          user.JwtVersion,
			AuthenticationState: auth.AuthenticationStateTwoFactor,
		}, nil
	}

	return &auth.UserClaims{
		TenantId:            tenant.ID,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}

func (s *AuthService) AuthenticateWithSmsCode(ctx context.Context, tenantId int64, phoneNumber string, code string) (*auth.UserClaims, error) {

	user, err := s.Pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByPhoneNumber(ctx, &phoneNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, AuthenticationFailedErr
			}
			return nil, err
		}

		authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, AuthenticationFailedErr
			}
			return nil, err
		}
		if authMethods.SmsCode == 0 {
			return nil, AuthenticationFailedErr
		}

		has, err := queries.UseOneTimeCode(ctx, &models.UseOneTimeCodeParams{UserID: user.ID, Code: code, ExpireAt: time.Now()})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, AuthenticationFailedErr
		}

		return user, nil
	})
	if err != nil {
		return nil, err
	}

	return &auth.UserClaims{
		TenantId:            tenantId,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}

func (s *AuthService) AuthenticateWithEmailCode(ctx context.Context, tenantId int64, email string, code string) (*auth.UserClaims, error) {

	user, err := s.Pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)
		user, err := queries.GetUserByEmail(ctx, &email)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, AuthenticationFailedErr
			}
			return nil, err
		}

		authMethods, err := queries.GetUserAuthenticationMethods(ctx, user.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, AuthenticationFailedErr
			}
			return nil, err
		}
		if authMethods.EmailCode == 0 {
			return nil, AuthenticationFailedErr
		}

		has, err := queries.UseOneTimeCode(ctx, &models.UseOneTimeCodeParams{UserID: user.ID, Code: code, ExpireAt: time.Now()})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, AuthenticationFailedErr
		}

		return user, nil
	})
	if err != nil {
		return nil, err
	}

	return &auth.UserClaims{
		TenantId:            tenantId,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}

func (s *AuthService) AuthenticateWithAuthenticatorApp(ctx context.Context, tenantId int64, userId int64, code string) (*auth.UserClaims, error) {
	user, err := s.Pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		authenticatorApp, err := queries.GetUserAuthenticatorApp(ctx, userId)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, AuthenticationFailedErr
			}
			return nil, err
		}

		match := totp.Validate(code, authenticatorApp.Secret)
		if !match {
			return nil, AuthenticationFailedErr
		}

		user, _ := queries.GetUserById(ctx, userId)
		return user, nil
	})
	if err != nil {
		return nil, err
	}

	return &auth.UserClaims{
		TenantId:            tenantId,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}

func (s *AuthService) AuthenticateWithSingleUseCode(ctx context.Context, tenantId int64, userId int64, code string) (*auth.UserClaims, error) {
	user, err := s.Pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		has, err := queries.UseBackupCode(ctx, &models.UseBackupCodeParams{UserID: userId, Code: code})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, AuthenticationFailedErr
		}

		user, _ := queries.GetUserById(ctx, userId)
		return user, nil
	})
	if err != nil {
		return nil, err
	}

	return &auth.UserClaims{
		TenantId:            tenantId,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}
