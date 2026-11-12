package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	authmodel "github.com/anchoranger/harbour/internal/auth"
)

type JwtClaims struct {
	User authmodel.UserClaims
	jwt.RegisteredClaims
}

type JwtTokenConfiguration struct {
	SecretKey []byte
	ExpireIn  time.Duration
}

type JwtConfiguration struct {
	AccessToken  JwtTokenConfiguration
	RefreshToken JwtTokenConfiguration
}

type JwtManager struct {
	JwtConfiguration
}

type Token interface {
	GetToken() string
}

type (
	AccessToken  string
	RefreshToken string
)

func (token AccessToken) GetToken() string {
	return string(token)
}

func (token RefreshToken) GetToken() string {
	return string(token)
}

func NewJwtManager(config JwtConfiguration) *JwtManager {
	return &JwtManager{config}
}

func (manager *JwtManager) Generate(params authmodel.UserClaims) (AccessToken, RefreshToken, error) {
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, JwtClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(manager.AccessToken.ExpireIn)),
		User:      params,
	})
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, JwtClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(manager.RefreshToken.ExpireIn)),
		User:      params,
	})

	s1, err := accessToken.SignedString(manager.AccessToken.SecretKey)
	if err != nil {
		return "", "", err
	}
	s2, err := refreshToken.SignedString(manager.RefreshToken.SecretKey)

	return AccessToken(s1), RefreshToken(s2), err
}

func (manager *JwtManager) Verify(tokenString Token) (*JwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString.GetToken(), &JwtClaims{}, func(token *jwt.Token) (any, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("unexpected token signing method")
		}

		switch tokenString.(type) {
		case *AccessToken:
			return manager.AccessToken.SecretKey, nil
		case *RefreshToken:
			return manager.RefreshToken.SecretKey, nil
		default:
			return nil, errors.New("unexpected key type")
		}
	})
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	jwtClaims, ok := token.Claims.(*JwtClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	return jwtClaims, nil
}
