package model

import (
	"time"

	"gorm.io/gorm"
)

type AuthenticationFactor uint8

// UsernamePasswordAuthentication is only compatible with tenant logins
type UsernamePasswordAuthentication struct {
	gorm.Model

	ID     uint
	UserID uint
	User   User
}

type EmailPasswordAuthentication struct {
	gorm.Model

	ID     uint
	UserID uint
	User   User
}

type SMSCodeAuthentication struct {
	gorm.Model

	ID          uint
	Name        string
	PhoneNumber string `gorm:"unique"` // follows E.164
	UserID      uint
	User        User
}

type EmailCodeAuthentication struct {
	gorm.Model

	ID     uint
	UserID uint
	User   User
}

type AuthenticatorAppAuthentication struct {
	gorm.Model

	ID          uint
	Name        string
	SecretValue string
	UserID      uint
	User        User
}

type SingleUseCodeAuthentication struct {
	gorm.Model

	ID     uint
	Code   string
	UserID uint
	User   User
}

type TimeLimitedTwoFactorToken struct {
	gorm.Model

	ID       uint
	Code     string
	ExpireAt time.Time
	Used     bool
	UserID   uint
	User     User
}
