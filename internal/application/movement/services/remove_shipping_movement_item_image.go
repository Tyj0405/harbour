package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
)

func (s *ShippingMovementService) RemoveShippingMovementItemImage(ctx context.Context, tenantID int64, request *shippingmovementv1.RemoveShippingMovementItemImageRequest) (*shippingmovementv1.RemoveShippingMovementItemImageResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		if err := removeMovementItemImage(ctx, models.New(tx), request.GetItemId(), request.GetFileId(), request.GetMovementType()); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippingmovementv1.RemoveShippingMovementItemImageResponse{}, nil
}
