package repository

import (
	"context"

	"github.com/icza/gox/slicesx"
	"go.uber.org/zap"
	"golang.org/x/exp/maps"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type CargoParams struct {
	ShowDeleted bool
	Mask        *typesv1.CargoReadMask
}

type CargoResults struct {
	*models.Cargo

	Unit        *models.UnitOfMeasure
	WarehouseId *int64
}

func (repo *Repository) resolveCargoRelationships(_ context.Context, _ CargoParams, _ map[int64]*CargoResults) error {
	return nil
}

type ListCargoParams struct {
	CargoParams

	WarehouseIds []int64
	Pagination   PaginationRequest
}

func (repo *Repository) ListCargos(ctx context.Context, params ListCargoParams) (Pagination[*CargoResults], error) {
	queries := repo.Queries()

	// ignore pagination. TODO: add pagination maybe
	ports, err := queries.ListWarehouseCargos(ctx, &models.ListWarehouseCargosParams{
		WarehouseIds:    params.WarehouseIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          params.Pagination.Offseti32(),
		Limit:           params.Pagination.PageSizei32(),
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list warehouse cargos", zap.Error(err), zap.Any("params", params))
		return Pagination[*CargoResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.ListWarehouseCargosRow) *CargoResults {
			return &CargoResults{&v.Cargo, &v.UnitOfMeasure, new(v.WarehouseID)}
		}),
		func(v *CargoResults) int64 { return v.ID },
	)

	pagination := params.Pagination.ToResult(uint(len(ports)))
	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveCargoRelationships(ctx, params.CargoParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve cargo relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*CargoResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}
