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

type WharfParams struct {
	ShowDeleted bool
	Mask        *typesv1.WharfReadMask
}

type WharfResults struct {
	*models.Wharf

	Berths         []*BerthResults
	Warehouses     []*WarehouseResults
	ContainerYards []*ContainerYardResults
	LiquidTanks    []*LiquidTankResults
}

func (repo *Repository) resolveWharfRelationships(ctx context.Context, params WharfParams, resultsMap map[int64]*WharfResults) error {
	wharfIds := maps.Keys(resultsMap)

	if params.Mask.Berths != nil {
		berths, err := repo.ListBerths(ctx, ListBerthParams{
			ShowDeleted: false,
			Mask:        params.Mask.Berths,
			Query:       nil,
			WharfIds:    wharfIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve wharf berths relationships")
			return err
		}

		for _, berth := range berths.Results {
			resultsMap[berth.WharfID].Berths = append(resultsMap[berth.WharfID].Berths, berth)
		}
	}

	if params.Mask.Warehouses != nil {
		warehouses, err := repo.ListWarehouses(ctx, ListWarehouseParams{
			ShowDeleted: false,
			Mask:        params.Mask.Warehouses,
			Query:       nil,
			WharfIds:    wharfIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve wharf warehouses relationships")
			return err
		}

		for _, warehouse := range warehouses.Results {
			resultsMap[warehouse.WharfID].Warehouses = append(resultsMap[warehouse.WharfID].Warehouses, warehouse)
		}
	}

	if params.Mask.ContainerYards != nil {
		containerYards, err := repo.ListContainerYards(ctx, ListContainerYardParams{
			ShowDeleted: false,
			Mask:        params.Mask.ContainerYards,
			Query:       nil,
			WharfIds:    wharfIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve wharf container yards relationships")
			return err
		}

		for _, containerYard := range containerYards.Results {
			resultsMap[containerYard.WharfID].ContainerYards = append(resultsMap[containerYard.WharfID].ContainerYards, containerYard)
		}
	}

	if params.Mask.LiquidTanks != nil {
		liquidTanks, err := repo.ListLiquidTanks(ctx, ListLiquidTankParams{
			ShowDeleted: false,
			Mask:        params.Mask.LiquidTanks,
			Query:       nil,
			WharfIds:    wharfIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve wharf liquid tanks relationships")
			return err
		}

		for _, liquidTank := range liquidTanks.Results {
			resultsMap[liquidTank.WharfID].LiquidTanks = append(resultsMap[liquidTank.WharfID].LiquidTanks, liquidTank)
		}
	}

	return nil
}

type ListWharfParams struct {
	WharfParams

	Query       *string
	TerminalIds []int64
	Pagination  PaginationRequest
}

func (repo *Repository) ListWharfs(ctx context.Context, params ListWharfParams) (Pagination[*WharfResults], error) {
	queries := repo.Queries()

	total, err := queries.CountWharf(ctx, &models.CountWharfParams{
		Query:           params.Query,
		TerminalIds:     params.TerminalIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count wharfs", zap.Error(err), zap.Any("params", params))
		return Pagination[*WharfResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	wharfs, err := queries.ListWharfs(ctx, &models.ListWharfsParams{
		Query:           params.Query,
		TerminalIds:     params.TerminalIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*WharfResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list wharfs", zap.Error(err), zap.Any("params", params))
		return Pagination[*WharfResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(wharfs, func(v *models.Wharf) *WharfResults {
			return &WharfResults{v, nil, nil, nil, nil}
		}),
		func(v *WharfResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveWharfRelationships(ctx, params.WharfParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve wharf relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*WharfResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetWharfParams struct {
	WharfParams

	Id int64
}

func (repo *Repository) GetWharf(ctx context.Context, params GetWharfParams) (*WharfResults, error) {
	queries := repo.Queries()

	wharfs, err := queries.GetWharfsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get wharf", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	wharf := wharfs[0]
	// forgor to add deleted at logic in sql so manually doing here
	if wharf.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*WharfResults{wharf.ID: {wharf, nil, nil, nil, nil}}
	if err := repo.resolveWharfRelationships(ctx, params.WharfParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve wharf relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
