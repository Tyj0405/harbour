package interceptor

import (
	"context"
	"strconv"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func getImpersonateId(ctx context.Context) (int64, bool) {
	info, ok := connect.CallInfoForServerContext(ctx)
	if !ok {
		return 0, false
	}

	userIdString := info.RequestHeader().Get("X-Impersonate-Id")
	if userIdString == "" {
		return 0, false
	}

	userId, err := strconv.ParseInt(userIdString, 10, 64)
	if err != nil {
		return 0, false
	}

	return userId, true
}

func NewAuthInterceptor(authManager *auth.AuthManager) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			// Check the token in handlers.
			currentUser, err := authManager.VerifyWithDatabase(ctx)
			if err != nil {
				return next(ctx, spec, stream)
			}

			if targetId, ok := getImpersonateId(ctx); ok {
				impersonateUser, err := authManager.Impersonate(ctx, currentUser, targetId)
				if err != nil {
					return connect.NewError(connect.CodePermissionDenied, "no permission to impersonate user")
				}
				currentUser = impersonateUser
			}

			ctx = user.WithContext(ctx, currentUser)

			return next(ctx, spec, stream)
		}
	}
}
