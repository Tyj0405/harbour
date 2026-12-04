package repository

import (
	"context"

	"github.com/icza/gox/slicesx"
	"go.uber.org/zap"
	"golang.org/x/exp/maps"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type ContainerParams struct {
	ShowDeleted bool
	Mask        *typesv1.ContainerReadMask
}

type ContainerResults struct {
	*models.Container

	Size            *models.ContainerStandardizedSize
	ContainerYardId *int64
}

func (repo *Repository) resolveContainerRelationships(_ context.Context, _ ContainerParams, _ map[int64]*ContainerResults) error {
	return nil
}

type ListContainerParams struct {
	ContainerParams

	ContainerYardIds []int64
	Pagination       PaginationRequest
}

func (repo *Repository) ListContainers(ctx context.Context, params ListContainerParams) (Pagination[*ContainerResults], error) {
	queries := repo.Queries()

	// ignore pagination. TODO: add pagination maybe
	ports, err := queries.ListContainerYardContainers(ctx, &models.ListContainerYardContainersParams{
		ContainerYardIds: params.ContainerYardIds,
		HideSoftDeleted:  !params.ShowDeleted,
		Offset:           params.Pagination.Offseti32(),
		Limit:            params.Pagination.PageSizei32(),
	})
	if err != nil {
		repo.logger.DebugContext(ctx, "failed to list ContainerYard Containers", zap.Error(err), zap.Any("params", params))
		return Pagination[*ContainerResults]{}, err
	}
	resultsMap := slicesx.PropMap(
		slicesx.Props(ports, func(v *models.ListContainerYardContainersRow) *ContainerResults {
			return &ContainerResults{&v.Container, &v.ContainerStandardizedSize, new(v.ContainerYardID)}
		}),
		func(v *ContainerResults) int64 { return v.ID },
	)

	pagination := params.Pagination.ToResult(uint(len(ports)))
	if params.Mask == nil {
		return pagination.ToPagination(maps.Values(resultsMap)), nil
	}

	if err := repo.resolveContainerRelationships(ctx, params.ContainerParams, resultsMap); err != nil {
		repo.logger.DebugContext(ctx, "failed to resolve Container relationships", zap.Error(err), zap.Any("params", params))
		return Pagination[*ContainerResults]{}, err
	}

	return pagination.ToPagination(maps.Values(resultsMap)), nil
}
