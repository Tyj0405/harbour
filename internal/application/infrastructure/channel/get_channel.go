package channel

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	channelv1 "github.com/anchoranger/harbour/gen/harbour/channel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *ChannelHandler) GetChannel(ctx context.Context, request *channelv1.GetChannelRequest) (*channelv1.GetChannelResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	channel, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.ChannelResults, error) {
		return repository.New(handler.logger, tx).GetChannel(ctx, repository.GetChannelParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get channel", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if channel == nil {
		return nil, common.ErrNotFound
	}

	return &channelv1.GetChannelResponse{Info: mapperpb.MapToChannelResult(channel)}, nil
}
