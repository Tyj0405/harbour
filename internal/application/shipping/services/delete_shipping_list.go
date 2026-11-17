package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) DeleteShippingList(ctx context.Context, tenantID int64, request *shippinglistv1.DeleteShippingListRequest) (*shippinglistv1.DeleteShippingListResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		deletedRows, err := models.New(tx).DeleteShippingList(ctx, request.GetId())
		if err != nil {
			return nil, fmt.Errorf("delete shipping list: %w", err)
		}
		if deletedRows == 0 {
			return nil, ErrShippingListNotFound
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.DeleteShippingListResponse{}, nil
}
