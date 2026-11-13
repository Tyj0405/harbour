package user

import (
	"context"

	"github.com/anchoranger/harbour/internal/auth"
)

type contextKey struct{}

func WithContext(ctx context.Context, user *auth.UserAuthenticationContext) context.Context {
	return context.WithValue(ctx, contextKey{}, user)
}

func FromContext(ctx context.Context) (*auth.UserAuthenticationContext, bool) {
	user, ok := ctx.Value(contextKey{}).(*auth.UserAuthenticationContext)
	return user, ok
}
