package auth

import (
	"context"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"gorm.io/gorm"
)

type TwoFactorService struct {
	Db *gorm.DB
}

func (s *TwoFactorService) SendSmsCode(ctx context.Context, phoneNumber string) error {
	// TODO
}

func (s *TwoFactorService) SendEmailCode(ctx context.Context, email string) error {
	// TODO
}

func (s *TwoFactorService) GetTwoFactorMethods(ctx context.Context, userID uint) (*authv1.GetTwoFactorResponse, error) {
	// TODO
}
