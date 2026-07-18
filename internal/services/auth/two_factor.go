package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TwoFactorService struct {
	Db *gorm.DB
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
	auth, err := gorm.G[model.SMSCodeAuthentication](s.Db).
		Joins(clause.InnerJoin.Association("User"), nil).
		Where(model.SMSCodeAuthentication{PhoneNumber: phoneNumber}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}

	code, err := s.generateSixDigitCode()
	if err != nil {
		return err
	}

	token := model.TimeLimitedTwoFactorToken{
		Code:     code,
		ExpireAt: time.Now().Add(5 * time.Minute),
		UserID:   auth.User.ID,
	}
	err = gorm.G[model.TimeLimitedTwoFactorToken](s.Db).Create(ctx, &token)
	if err != nil {
		return err
	}

	// TODO: Send SMS

	return nil
}

func (s *TwoFactorService) SendEmailCode(ctx context.Context, email string) error {
	user, err := gorm.G[model.User](s.Db).
		Where(model.User{Email: &email}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}

	code, err := s.generateSixDigitCode()
	if err != nil {
		return err
	}

	token := model.TimeLimitedTwoFactorToken{
		Code:     code,
		ExpireAt: time.Now().Add(5 * time.Minute),
		User:     user,
	}
	err = gorm.G[model.TimeLimitedTwoFactorToken](s.Db).Create(ctx, &token)
	if err != nil {
		return err
	}

	// TODO: Send Email

	return nil
}

func (s *TwoFactorService) GetTwoFactorMethods(ctx context.Context, userID uint) (*authv1.GetTwoFactorResponse, error) {
	user, err := gorm.G[model.User](s.Db).
		Joins(clause.LeftJoin.Association("SMSCode"), nil).
		Joins(clause.LeftJoin.Association("EmailCode"), nil).
		Joins(clause.LeftJoin.Association("AuthenticatorApp"), nil).
		Joins(clause.LeftJoin.Association("SingleUseCode"), nil).
		Where(model.User{ID: userID}).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &authv1.GetTwoFactorResponse{}, nil
	}

	var (
		sms   []*authv1.GetTwoFactorResponse_SmsTwoFactorInfo
		email []*authv1.GetTwoFactorResponse_EmailTwoFactorInfo
	)

	for _, auth := range sms {
		sms = append(sms, &authv1.GetTwoFactorResponse_SmsTwoFactorInfo{PhoneNumber: auth.PhoneNumber})
	}

	if user.Email != nil && user.EmailCode != nil {
		email = append(email, &authv1.GetTwoFactorResponse_EmailTwoFactorInfo{Email: *user.Email})
	}

	return &authv1.GetTwoFactorResponse{
		Sms:              sms,
		Email:            email,
		AuthenticatorApp: user.AuthenticatorApp != nil,
		SingleUseCode:    len(user.SingleUseCode) > 0,
	}, nil
}
