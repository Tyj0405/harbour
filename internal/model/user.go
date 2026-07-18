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
	AuthMethod     []UserAuthentication
	CreatedAt      time.Time
	UpdateAt       time.Time
}
