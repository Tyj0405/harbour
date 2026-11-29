package repository

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/exp/maps"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type ChannelParams struct {
	ShowDeleted bool
	Mask        *typesv1.ChannelReadMask
}

type ChannelResults struct {
	*models.Channel
}

func (repo *Repository) resolveChannelRelationships(_ context.Context, _ ChannelParams, _ map[int64]*ChannelResults) error {
	return nil
}

type ListChannelParams struct {
	ChannelParams

	Query      *string
	PortIds    []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListChannels(ctx context.Context, params ListChannelParams) (Pagination[*ChannelResults], error) {
	queries := repo.Queries()

	total, err := queries.CountChannel(ctx, &models.CountChannelParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count channels", zap.Error(err), zap.Any("params", params))
		return Pagination[*ChannelResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListChannels(ctx, &models.ListChannelsParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*ChannelResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list channels", zap.Error(err), zap.Any("params", params))
		return Pagination[*ChannelResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.Channel) *ChannelResults {
			return &ChannelResults{v}
		}),
		func(v *ChannelResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveChannelRelationships(ctx, params.ChannelParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve channel relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*ChannelResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetChannelParams struct {
	ChannelParams

	Id int64
}

func (repo *Repository) GetChannel(ctx context.Context, params GetChannelParams) (*ChannelResults, error) {
	queries := repo.Queries()

	channels, err := queries.GetChannelsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get channel", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	channel := channels[0]
	// forgor to add deleted at logic in sql so manually doing here
	if channel.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*ChannelResults{channel.ID: {channel}}
	if err := repo.resolveChannelRelationships(ctx, params.ChannelParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve channel relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
