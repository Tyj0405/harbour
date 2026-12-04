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

	Containers []*ContainerResults
}

func (repo *Repository) resolveContainerYardRelationships(ctx context.Context, params ContainerYardParams, resultsMap map[int64]*ContainerYardResults) error {
	containerYardIds := maps.Keys(resultsMap)

	if params.Mask.Containers != nil {
		containers, err := repo.ListContainers(ctx, ListContainerParams{
			ShowDeleted:      false,
			Mask:             params.Mask.Containers,
			ContainerYardIds: containerYardIds,
			Pagination:       NewMaxPaginationRequest(),
		})
		if err != nil {
			repo.logger.DebugContext(ctx, "failed to resolve container yard containers relationships")
			return err
		}

		for _, container := range containers.Results {
			if container.ContainerYardId == nil {
				continue
			}

			containerYardId := *container.ContainerYardId
			resultsMap[containerYardId].Containers = append(resultsMap[containerYardId].Containers, container)
		}
	}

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
			return &ContainerYardResults{v, nil}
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
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to get container yard", zap.Error(err), zap.Any("params", params))
		return nil, err
	}
	if len(containerYards) == 0 {
		return nil, nil
	}

	containerYard := containerYards[0]
	// forgor to add deleted at logic in sql so manually doing here
	if containerYard.DeletedAt != nil && !params.ShowDeleted {
		return nil, nil
	}

	resultsMap := map[int64]*ContainerYardResults{containerYard.ID: {containerYard, nil}}
	if err := repo.resolveContainerYardRelationships(ctx, params.ContainerYardParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve container yard relationships", zap.Error(err), zap.Any("params", params))
		return nil, err
	}

	return maps.Values(resultsMap)[0], nil
}

func (repo *Repository) MergeContainerYardContainers(ctx context.Context, containerYardId int64, containerIds []int64) error {
	_, err := repo.db.Exec(ctx, `
	MERGE INTO container_yard_containers old
	USING (SELECT unnest($2::bigint[]) "container_id") new
	ON old.container_yard_id = $1 AND old.container_id = new.container_id
	WHEN NOT MATCHED BY TARGET THEN
		INSERT VALUES ($1, new.role_id)
	WHEN NOT MATCHED BY SOURCE AND old.container_yard_id = $1 THEN
		DELETE;
	`, containerYardId, containerIds)
	return err
}
