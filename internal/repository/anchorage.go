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

type AnchorageParams struct {
	ShowDeleted bool
	Mask        *typesv1.AnchorageReadMask
}

type AnchorageResults struct {
	*models.Anchorage
}

func (repo *Repository) resolveAnchorageRelationships(_ context.Context, _ AnchorageParams, _ map[int64]*AnchorageResults) error {
	return nil
}

type ListAnchorageParams struct {
	AnchorageParams

	Query      *string
	PortIds    []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListAnchorages(ctx context.Context, params ListAnchorageParams) (Pagination[*AnchorageResults], error) {
	queries := repo.Queries()

	total, err := queries.CountAnchorage(ctx, &models.CountAnchorageParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count anchorages", zap.Error(err), zap.Any("params", params))
		return Pagination[*AnchorageResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	anchorages, err := queries.ListAnchorages(ctx, &models.ListAnchoragesParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*AnchorageResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list anchorages", zap.Error(err), zap.Any("params", params))
		return Pagination[*AnchorageResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(anchorages, func(v *models.Anchorage) *AnchorageResults {
			return &AnchorageResults{v}
		}),
		func(v *AnchorageResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveAnchorageRelationships(ctx, params.AnchorageParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve anchorage relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*AnchorageResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetAnchorageParams struct {
	AnchorageParams

	Id int64
}

func (repo *Repository) GetAnchorage(ctx context.Context, params GetAnchorageParams) (*AnchorageResults, error) {
	queries := repo.Queries()

	anchorages, err := queries.GetAnchoragesByIds(ctx, []int64{params.Id})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get anchorage", zap.Error(err), zap.Any("params", params))
		return nil, err
	}
	if len(anchorages) == 0 {
		return nil, nil
	}

	anchorage := anchorages[0]
	// forgor to add deleted at logic in sql so manually doing here
	if anchorage.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*AnchorageResults{anchorage.ID: {anchorage}}
	if err := repo.resolveAnchorageRelationships(ctx, params.AnchorageParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve anchorage relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
