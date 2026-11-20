package services

import (
	"context"
	"errors"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"

	"github.com/anchoranger/harbour/internal/ctx/ip"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rootmodels "github.com/anchoranger/harbour/gen/dbsqlc/root"
	"github.com/anchoranger/harbour/internal/auth"
)

func (s *AuthService) AuthenticateWithUsernamePassword(ctx context.Context, tenantIdentifier, username, password string) (*auth.UserClaims, error) {
	tenant, err := s.pool.WithRootSchema(ctx, func(ctx context.Context, tx pgx.Tx) (*rootmodels.Tenant, error) {
		queries := rootmodels.New(tx)

		return queries.GetTenantByIdentifier(ctx, tenantIdentifier)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAuthenticationFailed
		}

		return nil, err
	}

	user, err := s.pool.WithTenantSchema(ctx, tenant.ID, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByUsername(ctx, models.GetUserByUsernameParams{
			Username:        username,
			HideSoftDeleted: true,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				user, err = queries.GetUserByEmail(ctx, models.GetUserByEmailParams{
					Email:           &username,
					HideSoftDeleted: true,
				})
			} else {
				return nil, err
			}
		}

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &models.User{ID: 0, HashedPassword: nil}, nil
			}
			return nil, err
		}

		return user, nil
	})
	if err != nil {
		return nil, err
	}

	if user.HashedPassword == nil {
		_, _ = argon2id.ComparePasswordAndHash(password, "")
		return nil, ErrAuthenticationFailed
	}

	match, err := argon2id.ComparePasswordAndHash(password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, ErrAuthenticationFailed
	}

	twoFactor, err := s.pool.WithTenantSchema(ctx, tenant.ID, func(ctx context.Context, tx pgx.Tx) (*models.GetUserTwoFactorAuthenticationMethodsRow, error) {
		queries := models.New(tx)

		_ = queries.CreateAuthRecord(ctx, &models.CreateAuthRecordParams{
			UserID:    user.ID,
			IpAddress: gox.First(ip.FromContext(ctx)),
		})

		return queries.GetUserTwoFactorAuthenticationMethods(ctx, user.ID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAuthenticationFailed
	}
	if err != nil {
		return nil, err
	}

	if twoFactor.SmsCode+twoFactor.EmailCode+twoFactor.AuthenticatorApp > 0 {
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

func (s *AuthService) LoginWithIdPassword(ctx context.Context, tenantId, userId int64, password string) (*auth.UserClaims, error) {
	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		return models.New(tx).GetUserById(ctx, models.GetUserByIdParams{
			ID:              userId,
			HideSoftDeleted: true,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAuthenticationFailed
	}

	match, err := argon2id.ComparePasswordAndHash(password, *user.HashedPassword)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, ErrAuthenticationFailed
	}

	return &auth.UserClaims{
		TenantId:            tenantId,
		UserId:              user.ID,
		JwtVersion:          user.JwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	}, nil
}

func (s *AuthService) AuthenticateWithSmsCode(ctx context.Context, tenantId int64, phoneNumber, code string) (*auth.UserClaims, error) {
	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByPhoneNumber(ctx, models.GetUserByPhoneNumberParams{
			PhoneNumber:     &phoneNumber,
			HideSoftDeleted: true,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrAuthenticationFailed
			}
			return nil, err
		}

		authMethods, err := queries.GetUserTwoFactorAuthenticationMethods(ctx, user.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrAuthenticationFailed
			}
			return nil, err
		}
		if authMethods.SmsCode == 0 {
			return nil, ErrAuthenticationFailed
		}

		has, err := queries.UseOneTimeCode(ctx, &models.UseOneTimeCodeParams{UserID: user.ID, Code: code, ExpireAt: time.Now().In(time.UTC)})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, ErrAuthenticationFailed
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

func (s *AuthService) AuthenticateWithEmailCode(ctx context.Context, tenantId int64, email, code string) (*auth.UserClaims, error) {
	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)
		user, err := queries.GetUserByEmail(ctx, models.GetUserByEmailParams{
			Email:           &email,
			HideSoftDeleted: true,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrAuthenticationFailed
			}
			return nil, err
		}

		authMethods, err := queries.GetUserTwoFactorAuthenticationMethods(ctx, user.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrAuthenticationFailed
			}
			return nil, err
		}
		if authMethods.EmailCode == 0 {
			return nil, ErrAuthenticationFailed
		}

		has, err := queries.UseOneTimeCode(ctx, &models.UseOneTimeCodeParams{UserID: user.ID, Code: code, ExpireAt: time.Now().In(time.UTC)})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, ErrAuthenticationFailed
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

func (s *AuthService) AuthenticateWithAuthenticatorApp(ctx context.Context, tenantId, userId int64, code string) (*auth.UserClaims, error) {
	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		authenticatorApp, err := queries.GetUserAuthenticatorApp(ctx, userId)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrAuthenticationFailed
			}
			return nil, err
		}

		match := totp.Validate(code, authenticatorApp.Secret)
		if !match {
			return nil, ErrAuthenticationFailed
		}

		user, _ := queries.GetUserById(ctx, models.GetUserByIdParams{
			ID:              userId,
			HideSoftDeleted: true,
		})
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

func (s *AuthService) AuthenticateWithSingleUseCode(ctx context.Context, tenantId, userId int64, code string) (*auth.UserClaims, error) {
	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		has, err := queries.UseBackupCode(ctx, &models.UseBackupCodeParams{UserID: userId, Code: code})
		if err != nil {
			return nil, err
		}
		if has == 0 {
			return nil, ErrAuthenticationFailed
		}

		user, _ := queries.GetUserById(ctx, models.GetUserByIdParams{
			ID:              userId,
			HideSoftDeleted: true,
		})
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
