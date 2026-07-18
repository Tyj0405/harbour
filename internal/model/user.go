package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	ID             uint
	Username       string
	Email          *string `gorm:"unique"`
	HashedPassword *string
	Need2FA        bool
	TenantID       uint
	Tenant         Tenant

	// Auth
	UsernamePassword *UsernamePasswordAuthentication
	EmailPassword    *EmailPasswordAuthentication
	SMSCode          []SMSCodeAuthentication
	EmailCode        *EmailCodeAuthentication
	AuthenticatorApp *AuthenticatorAppAuthentication
	SingleUseCode    []SingleUseCodeAuthentication
	TimeLimitedToken []TimeLimitedTwoFactorToken

	CreatedAt time.Time
	UpdateAt  time.Time
}
