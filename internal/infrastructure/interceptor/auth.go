package interceptor

import (
	"context"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func NewAuthInterceptor(authManager *auth.AuthManager) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			// Check the token in handlers.
			_, currentUser, err := authManager.VerifyWithDatabase(ctx)
			if err != nil {
				return next(ctx, spec, stream)
			}

			ctx = user.WithContext(ctx, currentUser)

			return next(ctx, spec, stream)
		}
	}
}
