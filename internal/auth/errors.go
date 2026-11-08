package auth

import (
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

type AuthenticationTwoFactorRequiredErr struct {
	Context auth.TwoFactorContext
}

func (e *AuthenticationTwoFactorRequiredErr) Error() string {
	return "Alternative authentication method required"
}

type AuthenticationFailedErr struct{}

func (e *AuthenticationFailedErr) Error() string {
	return "Failed to authenticate"
}

type AuthenticationRepeatedMethodErr struct{}

func (e *AuthenticationRepeatedMethodErr) Error() string {
	return "Cannot use the same method for multifactor authentication"
}

type AuthenticationMismatchedTwoFactorContext struct {
	NewContext auth.TwoFactorContext
}

func (e *AuthenticationMismatchedTwoFactorContext) Error() string {
	return "User's multifactor context is mismatched with the selected two factor authentication result."
}
