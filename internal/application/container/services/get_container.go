package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	cargov1 "github.com/anchoranger/harbour/gen/harbour/cargo/v1"
	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
	cargoservices "github.com/anchoranger/harbour/internal/application/cargo/services"
)

func (s *ContainerService) GetContainer(ctx context.Context, tenantID int64, request *containerv1.GetContainerRequest) (*containerv1.GetContainerResponse, error) {
	var cargoIDs []int64
	container, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*models.GetContainerRow, error) {
		queries := models.New(tx)
		row, err := queries.GetContainer(ctx, request.GetContainerId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContainerNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get container: %w", err)
		}
		cargoIDs, err = queries.ListContainerCargoIDs(ctx, row.ID)
		if err != nil {
			return nil, fmt.Errorf("list container cargos: %w", err)
		}
		return row, nil
	})
	if err != nil {
		return nil, err
	}

	cargoService := cargoservices.NewService(s.pool)
	cargos := make([]*cargov1.CargoDetails, 0, len(cargoIDs))
	for _, cargoID := range cargoIDs {
		response, err := cargoService.GetCargo(ctx, tenantID, &cargov1.GetCargoRequest{CargoId: cargoID})
		if err != nil {
			return nil, fmt.Errorf("get container cargo %d: %w", cargoID, err)
		}
		cargos = append(cargos, response.Details)
	}

	return &containerv1.GetContainerResponse{
		Details: &containerv1.CargoContainerDetails{
			Info:   containerFromGetRow(container),
			Cargos: cargos,
		},
	}, nil
}
