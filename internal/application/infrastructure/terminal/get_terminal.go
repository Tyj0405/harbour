package terminal

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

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

	terminal, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.TerminalResults, error) {
		return repository.New(handler.logger, tx).GetTerminal(ctx, repository.GetTerminalParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get terminal", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if terminal == nil {
		return nil, common.ErrNotFound
	}

	return &terminalv1.GetTerminalResponse{Info: mapperpb.MapToTerminalResult(terminal)}, nil
}
