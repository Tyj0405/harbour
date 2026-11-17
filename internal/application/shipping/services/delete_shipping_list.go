package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) DeleteShippingList(ctx context.Context, tenantID int64, request *shippinglistv1.DeleteShippingListRequest) (*shippinglistv1.DeleteShippingListResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		if _, err := queries.GetShippingList(ctx, request.GetId()); errors.Is(err, pgx.ErrNoRows) {
			return struct{}{}, ErrShippingListNotFound
		} else if err != nil {
			return struct{}{}, fmt.Errorf("get shipping list: %w", err)
		}
		if err := s.movement.DeleteForShippingList(ctx, queries, request.GetId()); err != nil {
			return struct{}{}, err
		}
		if err := queries.DeleteAllShippingListItemImages(ctx, request.GetId()); err != nil {
			return struct{}{}, fmt.Errorf("delete shipping item images: %w", err)
		}
		if err := queries.DeleteShippingListItems(ctx, request.GetId()); err != nil {
			return struct{}{}, fmt.Errorf("delete shipping items: %w", err)
		}
		if err := queries.DeleteShippingRoutes(ctx, request.GetId()); err != nil {
			return struct{}{}, fmt.Errorf("delete shipping routes: %w", err)
		}
		deletedRows, err := queries.DeleteShippingList(ctx, request.GetId())
		if err != nil {
			return struct{}{}, fmt.Errorf("delete shipping list: %w", err)
		}
		if deletedRows == 0 {
			return struct{}{}, ErrShippingListNotFound
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.DeleteShippingListResponse{}, nil
}
