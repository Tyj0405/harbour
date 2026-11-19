package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
)

func (s *ShippingMovementService) ProgressShippingMovement(ctx context.Context, tenantID int64, request *shippingmovementv1.ProgressShippingMovementRequest) (*shippingmovementv1.ProgressShippingMovementResponse, error) {
	cargoIDs := make([]int64, 0, len(request.GetItems()))
	for _, item := range request.GetItems() {
		cargoIDs = append(cargoIDs, item.GetCargoId())
	}

	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		if _, err := queries.GetShippingList(ctx, request.GetShippingListId()); errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrShippingListNotFound
		} else if err != nil {
			return nil, fmt.Errorf("get shipping list: %w", err)
		}
		containsCargos, err := queries.ShippingListContainsCargos(ctx, &models.ShippingListContainsCargosParams{
			ShippingLabelID: request.GetShippingListId(),
			CargoIds:        cargoIDs,
		})
		if err != nil {
			return nil, fmt.Errorf("check shipping movement cargos: %w", err)
		}
		if !containsCargos {
			return nil, ErrCargoNotInShippingList
		}
		if err := createMovement(
			ctx, queries, request.GetShippingListId(), request.GetMovementType(),
			request.GetVesselId(), request.Remarks, request.GetItems(),
		); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippingmovementv1.ProgressShippingMovementResponse{}, nil
}
