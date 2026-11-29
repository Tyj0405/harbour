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

type BerthParams struct {
	ShowDeleted bool
	Mask        *typesv1.BerthReadMask
}

type BerthResults struct {
	*models.Berth
}

func (repo *Repository) resolveBerthRelationships(_ context.Context, _ BerthParams, _ map[int64]*BerthResults) error {
	return nil
}

type ListBerthParams struct {
	BerthParams

	Query      *string
	WharfIds   []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListBerths(ctx context.Context, params ListBerthParams) (Pagination[*BerthResults], error) {
	queries := repo.Queries()

	total, err := queries.CountBerth(ctx, &models.CountBerthParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count berths", zap.Error(err), zap.Any("params", params))
		return Pagination[*BerthResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListBerths(ctx, &models.ListBerthsParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*BerthResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list berths", zap.Error(err), zap.Any("params", params))
		return Pagination[*BerthResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.Berth) *BerthResults {
			return &BerthResults{v}
		}),
		func(v *BerthResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveBerthRelationships(ctx, params.BerthParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve berth relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*BerthResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetBerthParams struct {
	BerthParams

	Id int64
}

func (repo *Repository) GetBerth(ctx context.Context, params GetBerthParams) (*BerthResults, error) {
	queries := repo.Queries()

	berths, err := queries.GetBerthsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get berth", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	berth := berths[0]
	// forgor to add deleted at logic in sql so manually doing here
	if berth.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*BerthResults{berth.ID: {berth}}
	if err := repo.resolveBerthRelationships(ctx, params.BerthParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve berth relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
