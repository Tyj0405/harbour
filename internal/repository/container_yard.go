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

type ContainerYardParams struct {
	ShowDeleted bool
	Mask        *typesv1.ContainerYardReadMask
}

type ContainerYardResults struct {
	*models.ContainerYard
}

func (repo *Repository) resolveContainerYardRelationships(_ context.Context, _ ContainerYardParams, _ map[int64]*ContainerYardResults) error {
	return nil
}

type ListContainerYardParams struct {
	ContainerYardParams

	Query      *string
	WharfIds   []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListContainerYards(ctx context.Context, params ListContainerYardParams) (Pagination[*ContainerYardResults], error) {
	queries := repo.Queries()

	total, err := queries.CountContainerYard(ctx, &models.CountContainerYardParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count container yards", zap.Error(err), zap.Any("params", params))
		return Pagination[*ContainerYardResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListContainerYards(ctx, &models.ListContainerYardsParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*ContainerYardResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list container yards", zap.Error(err), zap.Any("params", params))
		return Pagination[*ContainerYardResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.ContainerYard) *ContainerYardResults {
			return &ContainerYardResults{v}
		}),
		func(v *ContainerYardResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveContainerYardRelationships(ctx, params.ContainerYardParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve container yard relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*ContainerYardResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetContainerYardParams struct {
	ContainerYardParams

	Id int64
}

func (repo *Repository) GetContainerYard(ctx context.Context, params GetContainerYardParams) (*ContainerYardResults, error) {
	queries := repo.Queries()

	containerYards, err := queries.GetContainerYardsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get container yard", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	containerYard := containerYards[0]
	// forgor to add deleted at logic in sql so manually doing here
	if containerYard.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*ContainerYardResults{containerYard.ID: {containerYard}}
	if err := repo.resolveContainerYardRelationships(ctx, params.ContainerYardParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve container yard relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
