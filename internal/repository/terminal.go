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

type TerminalParams struct {
	ShowDeleted bool
	Mask        *typesv1.TerminalReadMask
}

type TerminalResults struct {
	*models.Terminal

	Wharfs []*WharfResults
}

func (repo *Repository) resolveTerminalRelationships(ctx context.Context, params TerminalParams, resultsMap map[int64]*TerminalResults) error {
	terminalIds := maps.Keys(resultsMap)

	if params.Mask.Wharf != nil {
		wharfs, err := repo.ListWharfs(ctx, ListWharfParams{
			ShowDeleted: false,
			Mask:        params.Mask.Wharf,
			Query:       nil,
			TerminalIds: terminalIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve terminal wharfs relationships")
			return err
		}

		for _, wharf := range wharfs.Results {
			resultsMap[wharf.TerminalID].Wharfs = append(resultsMap[wharf.TerminalID].Wharfs, wharf)
		}
	}

	return nil
}

type ListTerminalParams struct {
	TerminalParams

	Query      *string
	PortIds    []int64
	Pagination PaginationRequest
}

func (repo *Repository) ListTerminals(ctx context.Context, params ListTerminalParams) (Pagination[*TerminalResults], error) {
	queries := repo.Queries()

	total, err := queries.CountTerminal(ctx, &models.CountTerminalParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list terminals", zap.Error(err), zap.Any("params", params))
		return Pagination[*TerminalResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListTerminals(ctx, &models.ListTerminalsParams{
		Query:           params.Query,
		PortIds:         params.PortIds,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*TerminalResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list terminals", zap.Error(err), zap.Any("params", params))
		return Pagination[*TerminalResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.Terminal) *TerminalResults {
			return &TerminalResults{v, nil}
		}),
		func(v *TerminalResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveTerminalRelationships(ctx, params.TerminalParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve terminal relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*TerminalResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetTerminalParams struct {
	TerminalParams

	Id int64
}

func (repo *Repository) GetTerminal(ctx context.Context, params GetTerminalParams) (*TerminalResults, error) {
	queries := repo.Queries()

	terminals, err := queries.GetTerminalsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get terminal", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	terminal := terminals[0]
	// forgor to add deleted at logic in sql so manually doing here
	if terminal.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*TerminalResults{terminal.ID: {terminal, nil}}
	if err := repo.resolveTerminalRelationships(ctx, params.TerminalParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve terminal relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
