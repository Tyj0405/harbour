package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
)

func (s *ContainerService) UpdateContainer(ctx context.Context, tenantID int64, request *containerv1.UpdateContainerRequest) (*containerv1.UpdateContainerResponse, error) {
	info := request.GetInfo()
	if hasDuplicateIDs(info.GetCargoIds()) {
		return nil, ErrDuplicateCargo
	}

	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		if info.SizeId != nil {
			exists, err := queries.ContainerSizeExists(ctx, info.GetSizeId())
			if err != nil {
				return nil, fmt.Errorf("check container size: %w", err)
			}
			if !exists {
				return nil, ErrContainerSizeNotFound
			}
		}
		cargosExist, err := queries.ContainerCargosExist(ctx, info.GetCargoIds())
		if err != nil {
			return nil, fmt.Errorf("check container cargos: %w", err)
		}
		if !cargosExist {
			return nil, ErrCargoNotFound
		}

		updatedRows, err := queries.UpdateContainer(ctx, &models.UpdateContainerParams{
			UpdateCin:   info.Cin != nil,
			Cin:         info.GetCin(),
			UpdateSize:  info.SizeId != nil,
			SizeID:      info.GetSizeId(),
			ContainerID: request.GetId(),
		})
		if err != nil {
			return nil, fmt.Errorf("update container: %w", err)
		}
		if updatedRows == 0 {
			return nil, ErrContainerNotFound
		}

		if err := queries.DeleteContainerCargos(ctx, request.GetId()); err != nil {
			return nil, fmt.Errorf("replace container cargos: %w", err)
		}
		if err := queries.CreateContainerCargosBatch(ctx, &models.CreateContainerCargosBatchParams{
			ContainerID: request.GetId(),
			CargoIds:    info.GetCargoIds(),
		}); err != nil {
			return nil, fmt.Errorf("attach cargos to container: %w", err)
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &containerv1.UpdateContainerResponse{}, nil
}
