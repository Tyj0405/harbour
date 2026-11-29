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

type LiquidTankParams struct {
	ShowDeleted bool
	Mask        *typesv1.LiquidTankReadMask
}

type LiquidTankResults struct {
	*models.LiquidTank
}

func (repo *Repository) resolveLiquidTankRelationships(_ context.Context, _ LiquidTankParams, _ map[int64]*LiquidTankResults) error {
	return nil
}

type ListLiquidTankParams struct {
	LiquidTankParams

	Query      *string
	WharfIds   []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListLiquidTanks(ctx context.Context, params ListLiquidTankParams) (Pagination[*LiquidTankResults], error) {
	queries := repo.Queries()

	total, err := queries.CountLiquidTank(ctx, &models.CountLiquidTankParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count liquid tanks", zap.Error(err), zap.Any("params", params))
		return Pagination[*LiquidTankResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListLiquidTanks(ctx, &models.ListLiquidTanksParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*LiquidTankResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list liquid tanks", zap.Error(err), zap.Any("params", params))
		return Pagination[*LiquidTankResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.LiquidTank) *LiquidTankResults {
			return &LiquidTankResults{v}
		}),
		func(v *LiquidTankResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveLiquidTankRelationships(ctx, params.LiquidTankParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve liquid tank relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*LiquidTankResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetLiquidTankParams struct {
	LiquidTankParams

	Id int64
}

func (repo *Repository) GetLiquidTank(ctx context.Context, params GetLiquidTankParams) (*LiquidTankResults, error) {
	queries := repo.Queries()

	liquidTanks, err := queries.GetLiquidTanksByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get liquid tank", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	liquidTank := liquidTanks[0]
	// forgor to add deleted at logic in sql so manually doing here
	if liquidTank.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*LiquidTankResults{liquidTank.ID: {liquidTank}}
	if err := repo.resolveLiquidTankRelationships(ctx, params.LiquidTankParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve liquid tank relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
