package claims

import (
	"context"

	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

type contextKey struct{}

func WithContext(ctx context.Context, claims *auth.UserClaims) context.Context {
	return context.WithValue(ctx, contextKey{}, claims)
}

func FromContext(ctx context.Context) (*auth.UserClaims, bool) {
	claims, ok := ctx.Value(contextKey{}).(*auth.UserClaims)
	return claims, ok
}

func IsAuthenticated(ctx context.Context, state auth.AuthenticationState) bool {
	if claims, ok := FromContext(ctx); ok {
		return claims.AuthenticationState >= state
	}
	return false
}
