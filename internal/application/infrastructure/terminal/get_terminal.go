package terminal

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	terminalv1 "github.com/anchoranger/harbour/gen/harbour/terminal/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *TerminalHandler) GetTerminal(ctx context.Context, request *terminalv1.GetTerminalRequest) (*terminalv1.GetTerminalResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	terminal, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Terminal, error) {
		terminals, err := models.New(tx).GetTerminalsByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return terminals[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get terminal", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if terminal == nil {
		return nil, common.ErrNotFound
	}

	return &terminalv1.GetTerminalResponse{Info: mapperpb.MapToTerminal(terminal)}, nil
}
