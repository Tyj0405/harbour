package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ShippingMovementService) UpdateShippingMovementItem(ctx context.Context, tenantID int64, request *shippingmovementv1.UpdateShippingMovementItemRequest) (*shippingmovementv1.UpdateShippingMovementItemResponse, error) {
	item := request.GetItem()
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		if item.CargoId != nil {
			var shippingListID int64
			var err error
			switch request.GetMovementType() {
			case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
				shippingListID, err = queries.GetOnloadingMovementItemShippingListID(ctx, request.GetId())
			case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
				shippingListID, err = queries.GetUnloadingMovementItemShippingListID(ctx, request.GetId())
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrShippingItemNotFound
			}
			if err != nil {
				return nil, fmt.Errorf("get shipping movement item: %w", err)
			}
			belongs, err := queries.ShippingListContainsCargos(ctx, &models.ShippingListContainsCargosParams{
				ShippingLabelID: shippingListID,
				CargoIds:        []int64{item.GetCargoId()},
			})
			if err != nil {
				return nil, fmt.Errorf("check shipping movement cargo: %w", err)
			}
			if !belongs {
				return nil, ErrCargoNotInShippingList
			}
		}
		if err := updateMovementItem(ctx, queries, request.GetId(), request.GetMovementType(), item.CargoId, item.Remarks, item.GetImages()); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippingmovementv1.UpdateShippingMovementItemResponse{}, nil
}
