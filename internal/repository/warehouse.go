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

type WarehouseParams struct {
	ShowDeleted bool
	Mask        *typesv1.WarehouseReadMask
}

type WarehouseResults struct {
	*models.Warehouse

	Cargos []*CargoResults
}

func (repo *Repository) resolveWarehouseRelationships(ctx context.Context, params WarehouseParams, resultsMap map[int64]*WarehouseResults) error {
	warehouseIds := maps.Keys(resultsMap)

	if params.Mask.Cargos != nil {
		Cargos, err := repo.ListCargos(ctx, ListCargoParams{
			ShowDeleted:  false,
			Mask:         params.Mask.Cargos,
			WarehouseIds: warehouseIds,
			Pagination:   NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve warehouse cargos relationships")
			return err
		}

		for _, Cargo := range Cargos.Results {
			if Cargo.WarehouseId == nil {
				continue
			}

			warehouseId := *Cargo.WarehouseId
			resultsMap[warehouseId].Cargos = append(resultsMap[warehouseId].Cargos, Cargo)
		}
	}

	return nil
}

type ListWarehouseParams struct {
	WarehouseParams

	Query      *string
	WharfIds   []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListWarehouses(ctx context.Context, params ListWarehouseParams) (Pagination[*WarehouseResults], error) {
	queries := repo.Queries()

	total, err := queries.CountWarehouse(ctx, &models.CountWarehouseParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count warehouses", zap.Error(err), zap.Any("params", params))
		return Pagination[*WarehouseResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListWarehouses(ctx, &models.ListWarehousesParams{
		Query:           params.Query,
		WharfIds:        params.WharfIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*WarehouseResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list warehouses", zap.Error(err), zap.Any("params", params))
		return Pagination[*WarehouseResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.Warehouse) *WarehouseResults {
			return &WarehouseResults{v, nil}
		}),
		func(v *WarehouseResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveWarehouseRelationships(ctx, params.WarehouseParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve warehouse relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*WarehouseResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetWarehouseParams struct {
	WarehouseParams

	Id int64
}

func (repo *Repository) GetWarehouse(ctx context.Context, params GetWarehouseParams) (*WarehouseResults, error) {
	queries := repo.Queries()

	warehouses, err := queries.GetWarehousesByIds(ctx, []int64{params.Id})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get warehouse", zap.Error(err), zap.Any("params", params))
		return nil, err
	}
	if len(warehouses) == 0 {
		return nil, nil
	}

	warehouse := warehouses[0]
	// forgor to add deleted at logic in sql so manually doing here
	if warehouse.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*WarehouseResults{warehouse.ID: {warehouse, nil}}
	if err := repo.resolveWarehouseRelationships(ctx, params.WarehouseParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve warehouse relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}

func (repo *Repository) MergeWarehouseCargos(ctx context.Context, warehouseId int64, cargoIds []int64) error {
	_, err := repo.db.Exec(ctx, `
	MERGE INTO warehouse_cargos old
	USING (SELECT unnest($2::bigint[]) "cargo_id") new
	ON old.warehouse_id = $1 AND old.cargo_id = new.cargo_id
	WHEN NOT MATCHED BY TARGET THEN
		INSERT VALUES ($1, new.cargo_id)
	WHEN NOT MATCHED BY SOURCE AND old.warehouse_id = $1 THEN
		DELETE;
	`, warehouseId, cargoIds)
	return err
}
