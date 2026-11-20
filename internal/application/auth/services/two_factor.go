package services

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anchoranger/harbour/internal/auth"

	models2 "github.com/anchoranger/harbour/internal/models"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *AuthService) SendSmsCode(ctx context.Context, tenantId int64, phoneNumber string) error {
	code, err := auth.GenerateSixDigitCode()
	if err != nil {
		return err
	}

	_, err = s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByPhoneNumber(ctx, models.GetUserByPhoneNumberParams{
			PhoneNumber:     &phoneNumber,
			HideSoftDeleted: true,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		_, err = queries.CreateOneTimeCode(ctx, &models.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(15 * time.Minute)})
		if err != nil {
			return nil, err
		}

		// TODO: Send SMS

		return user, nil
	})
	return err
}

func (s *AuthService) SendEmailCode(ctx context.Context, tenantId int64, emailAddress string) error {
	code, err := auth.GenerateSixDigitCode()
	if err != nil {
		return err
	}

	user, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByEmail(ctx, models.GetUserByEmailParams{
			Email:           &emailAddress,
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		_, err = queries.CreateOneTimeCode(ctx, &models.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(15 * time.Minute)})
		if err != nil {
			return nil, err
		}

		return user, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	return auth.SendOneTimeCodeEmail(s.email, *user.Email, models2.OneTimeCodeEmailContext{
		Username:     user.Username,
		Code:         code,
		ValidMinutes: 15,
		Reason:       "Account Login",
	})
}

func (s *AuthService) GetTwoFactorMethods(ctx context.Context, tenantId, userID int64) (*authv1.GetTwoFactorResponse, error) {
	authMethods, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.GetUserTwoFactorAuthenticationMethodsRow, error) {
		queries := models.New(tx)

		return queries.GetUserTwoFactorAuthenticationMethods(ctx, userID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return &authv1.GetTwoFactorResponse{}, nil
	}
	if err != nil {
		return nil, err
	}

	var (
		smsInfo   []*typesv1.SmsTwoFactorInfo
		emailInfo []*typesv1.EmailTwoFactorInfo
	)

	if phoneNumber := authMethods.PhoneNumber; authMethods.SmsCode > 0 && phoneNumber != nil {
		smsInfo = append(smsInfo, &typesv1.SmsTwoFactorInfo{PhoneNumber: *phoneNumber})
	}

	if emailAddress := authMethods.Email; authMethods.EmailCode > 0 && emailAddress != nil {
		emailInfo = append(emailInfo, &typesv1.EmailTwoFactorInfo{Email: *emailAddress})
	}

	return &authv1.GetTwoFactorResponse{
		Sms:              smsInfo,
		Email:            emailInfo,
		AuthenticatorApp: authMethods.AuthenticatorApp > 0,
		SingleUseCode:    authMethods.BackupCode > 0,
	}, nil
}
