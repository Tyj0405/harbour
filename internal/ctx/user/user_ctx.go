package user

import (
	"context"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

type contextKey struct{}

func WithContext(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, contextKey{}, user)
}

func FromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(contextKey{}).(*models.User)
	return user, ok
}
