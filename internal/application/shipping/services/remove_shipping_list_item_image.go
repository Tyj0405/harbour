package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) RemoveShippingListItemImage(ctx context.Context, tenantID int64, request *shippinglistv1.RemoveShippingListItemImageRequest) (*shippinglistv1.RemoveShippingListItemImageResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		deletedRows, err := models.New(tx).DeleteShippingListItemImage(ctx, &models.DeleteShippingListItemImageParams{
			ItemID: request.GetItemId(),
			FileID: request.GetFileId(),
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("delete shipping item image: %w", err)
		}
		if deletedRows == 0 {
			return struct{}{}, ErrShippingItemImageNotFound
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.RemoveShippingListItemImageResponse{}, nil
}
