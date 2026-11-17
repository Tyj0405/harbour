package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) RemoveShippingListItem(ctx context.Context, tenantID int64, request *shippinglistv1.RemoveShippingListItemRequest) (*shippinglistv1.RemoveShippingListItemResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		if err := queries.DeleteShippingListItemImages(ctx, request.GetId()); err != nil {
			return struct{}{}, fmt.Errorf("delete shipping item images: %w", err)
		}
		deletedRows, err := queries.DeleteShippingListItem(ctx, request.GetId())
		if err != nil {
			return struct{}{}, fmt.Errorf("delete shipping item: %w", err)
		}
		if deletedRows == 0 {
			return struct{}{}, ErrShippingItemNotFound
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.RemoveShippingListItemResponse{}, nil
}
