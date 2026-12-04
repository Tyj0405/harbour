package terminal

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	terminalv1 "github.com/anchoranger/harbour/gen/harbour/terminal/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *TerminalHandler) DeleteTerminal(ctx context.Context, request *terminalv1.DeleteTerminalRequest) (*terminalv1.DeleteTerminalResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).SoftDeleteTerminalsByIds(ctx, []int64{request.Id})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to soft delete terminal", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &terminalv1.DeleteTerminalResponse{}, nil
}
