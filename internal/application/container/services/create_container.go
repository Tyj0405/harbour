package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
)

func (s *ContainerService) CreateContainer(ctx context.Context, tenantID int64, request *containerv1.CreateContainerRequest) (*containerv1.CreateContainerResponse, error) {
	info := request.GetInfo()
	if hasDuplicateIDs(info.GetCargoIds()) {
		return nil, ErrDuplicateCargo
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)
		sizeExists, err := queries.ContainerSizeExists(ctx, info.GetSizeId())
		if err != nil {
			return 0, fmt.Errorf("check container size: %w", err)
		}
		if !sizeExists {
			return 0, ErrContainerSizeNotFound
		}
		cargosExist, err := queries.ContainerCargosExist(ctx, info.GetCargoIds())
		if err != nil {
			return 0, fmt.Errorf("check container cargos: %w", err)
		}
		if !cargosExist {
			return 0, ErrCargoNotFound
		}

		containerID, err := queries.CreateContainer(ctx, &models.CreateContainerParams{
			Cin:    info.GetCin(),
			SizeID: info.GetSizeId(),
		})
		if err != nil {
			return 0, fmt.Errorf("create container: %w", err)
		}
		for _, cargoID := range info.GetCargoIds() {
			if err := queries.CreateContainerCargo(ctx, &models.CreateContainerCargoParams{
				ContainerID: containerID,
				CargoID:     cargoID,
			}); err != nil {
				return 0, fmt.Errorf("attach cargo %d to container: %w", cargoID, err)
			}
		}
		return containerID, nil
	})
	if err != nil {
		return nil, err
	}
	return &containerv1.CreateContainerResponse{CreatedId: createdID}, nil
}
