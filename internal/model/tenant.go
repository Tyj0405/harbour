package model

import (
	"time"

	"gorm.io/gorm"
)

type Tenant struct {
	gorm.Model

	ID         uint
	Name       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	RootUserID uint
	RootUser   TenantUser
}

type TenantUser struct {
	gorm.Model

	ID       uint
	TenantID uint `gorm:"primaryKey"`
	UserID   uint `gorm:"primaryKey;unique"`
}
