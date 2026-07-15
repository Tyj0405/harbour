package model

import (
	"time"

	"gorm.io/gorm"
)

type AuthenticationFactor uint8

type UserAuthentication struct {
	gorm.Model

	UserID             uint `gorm:"primaryKey"`
	User               User
	AuthenticationID   uint `gorm:"primaryKey"`
	AuthenticationType string
}

const (
	SomethingYouKnow AuthenticationFactor = iota
	SomethingYouHave
	SomethingYouAre
	SomewhereYouAre
	SomethingYouDo
)

type LoginMethod interface {
	GetFactor() AuthenticationFactor
}

// UsernamePasswordAuthentication is only compatible with tenant logins
type UsernamePasswordAuthentication struct {
	gorm.Model

	ID   uint
	User UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a UsernamePasswordAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouKnow
}

type EmailPasswordAuthentication struct {
	gorm.Model

	ID   uint
	User UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a EmailPasswordAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouKnow
}

type SMSCodeAuthentication struct {
	gorm.Model

	ID          uint
	Name        string
	PhoneNumber string               `gorm:"unique"` // follows E.164
	User        []UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a SMSCodeAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouHave
}

type EmailCodeAuthentication struct {
	gorm.Model

	ID   uint
	User UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a EmailCodeAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouHave
}

type AuthenticatorAppAuthentication struct {
	gorm.Model

	ID          uint
	Name        string
	SecretValue string
	User        UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a AuthenticatorAppAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouHave
}

type SingleUseCodeAuthentication struct {
	gorm.Model

	ID   uint
	Code string
	User []UserAuthentication `gorm:"polymorphic:Authentication"`
}

func (a SingleUseCodeAuthentication) GetFactor() AuthenticationFactor {
	return SomethingYouHave
}

type ForgotPasswordToken struct {
	gorm.Model

	ID       uint
	Selector string
	Token    string
	ExpireAt time.Time
	UserID   uint
	User     User
}
