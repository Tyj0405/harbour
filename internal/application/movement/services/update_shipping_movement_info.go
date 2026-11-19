package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
)

func (s *ShippingMovementService) UpdateShippingMovementInfo(ctx context.Context, tenantID int64, request *shippingmovementv1.UpdateShippingMovementInfoRequest) (*shippingmovementv1.UpdateShippingMovementInfoResponse, error) {
	info := request.GetInfo()
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		if err := updateMovementInfo(ctx, queries, request.GetShippingListId(), request.GetMovementType(), info); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippingmovementv1.UpdateShippingMovementInfoResponse{}, nil
}
