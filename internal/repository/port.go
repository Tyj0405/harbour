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

type PortParams struct {
	ShowDeleted bool
	Mask        *typesv1.PortReadMask
}

type PortResults struct {
	*models.Port

	Anchorages []*AnchorageResults
	Channels   []*ChannelResults
	Terminals  []*TerminalResults
}

func (repo *Repository) resolvePortRelationships(ctx context.Context, params PortParams, resultsMap map[int64]*PortResults) error {
	portIds := maps.Keys(resultsMap)

	if params.Mask.Anchorages != nil {
		anchorages, err := repo.ListAnchorages(ctx, ListAnchorageParams{
			ShowDeleted: false,
			Mask:        params.Mask.Anchorages,
			Query:       nil,
			PortIds:     portIds,
			Pagination:  NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve port anchorages relationships")
			return err
		}

		for _, anchorage := range anchorages.Results {
			resultsMap[anchorage.PortID].Anchorages = append(resultsMap[anchorage.PortID].Anchorages, anchorage)
		}
	}

	if params.Mask.Channels != nil {
		channels, err := repo.ListChannels(ctx, ListChannelParams{
			ShowDeleted: false,
			Mask:        params.Mask.Channels,
			Pagination:  NewMaxPaginationRequest(),
			Query:       nil,
			PortIds:     portIds,
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve port channels relationships")
			return err
		}

		for _, channel := range channels.Results {
			resultsMap[channel.PortID].Channels = append(resultsMap[channel.PortID].Channels, channel)
		}
	}

	if params.Mask.Terminals != nil {
		terminals, err := repo.ListTerminals(ctx, ListTerminalParams{
			ShowDeleted: false,
			Mask:        params.Mask.Terminals,
			Pagination:  NewMaxPaginationRequest(),
			Query:       nil,
			PortIds:     portIds,
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve port terminals relationships")
			return err
		}

		for _, terminal := range terminals.Results {
			resultsMap[terminal.PortID].Terminals = append(resultsMap[terminal.PortID].Terminals, terminal)
		}
	}

	return nil
}

type ListPortParams struct {
	PortParams

	Query      *string
	Pagination PaginationRequest
}

func (repo *Repository) ListPorts(ctx context.Context, params ListPortParams) (Pagination[*PortResults], error) {
	queries := repo.Queries()

	total, err := queries.CountPorts(ctx, models.CountPortsParams{
		Query:           params.Query,
		HideSoftDeleted: !params.ShowDeleted,
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to count ports", zap.Error(err), zap.Any("params", params))
		return Pagination[*PortResults]{}, err
	}

	pagination := params.Pagination.ToResult(uint(total))

	ports, err := queries.ListPorts(ctx, &models.ListPortsParams{
		Query:           params.Query,
		HideSoftDeleted: !params.ShowDeleted,
		Offset:          pagination.Offseti32(),
		Limit:           pagination.PageSizei32(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Pagination[*PortResults]{}, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list ports", zap.Error(err), zap.Any("params", params))
		return Pagination[*PortResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.Port) *PortResults {
			return &PortResults{v, nil, nil, nil}
		}),
		func(v *PortResults) int64 { return v.ID },
	)

	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolvePortRelationships(ctx, params.PortParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve port relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*PortResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}

type GetPortParams struct {
	PortParams

	Id int64
}

func (repo *Repository) GetPort(ctx context.Context, params GetPortParams) (*PortResults, error) {
	queries := repo.Queries()

	ports, err := queries.GetPortsByIds(ctx, []int64{params.Id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get port", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	port := ports[0]
	// forgor to add deleted at logic in sql so manually doing here
	if port.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*PortResults{port.ID: {port, nil, nil, nil}}
	if err := repo.resolvePortRelationships(ctx, params.PortParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve port relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}
