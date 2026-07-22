package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/dbsqlc"
	"github.com/jackc/pgx/v5"
)

type TwoFactorService struct {
	Db *pgx.Conn
	// SMS service
}

func (s *TwoFactorService) generateSixDigitCode() (string, error) {
	code, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", code), nil
}

func (s *TwoFactorService) SendSmsCode(ctx context.Context, phoneNumber string) error {
	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByPhoneNumber(ctx, &phoneNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	code, err := s.generateSixDigitCode()
	if err != nil {
		return err
	}

	_, err = queries.CreateOneTimeCode(ctx, &dbsqlc.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(5 * time.Minute)})
	if err != nil {
		return err
	}

	// TODO: Send SMS

	return nil
}

func (s *TwoFactorService) SendEmailCode(ctx context.Context, email string) error {
	queries := dbsqlc.New(s.Db)

	user, err := queries.GetUserByEmail(ctx, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	code, err := s.generateSixDigitCode()
	if err != nil {
		return err
	}

	_, err = queries.CreateOneTimeCode(ctx, &dbsqlc.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(5 * time.Minute)})
	if err != nil {
		return err
	}

	// TODO: Send Email

	return nil
}

func (s *TwoFactorService) GetTwoFactorMethods(ctx context.Context, userID int64) (*authv1.GetTwoFactorResponse, error) {
	queries := dbsqlc.New(s.Db)

	authMethods, err := queries.GetUserAuthenticationMethods(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return &authv1.GetTwoFactorResponse{}, nil
	}

	return &authv1.GetTwoFactorResponse{
		Sms:              authMethods.SmsCode > 0,
		Email:            authMethods.EmailCode > 0,
		AuthenticatorApp: authMethods.AuthenticatorApp > 0,
		SingleUseCode:    authMethods.BackupCode > 0,
	}, nil
}
