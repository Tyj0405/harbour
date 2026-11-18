package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) GetShippingList(ctx context.Context, tenantID int64, request *shippinglistv1.GetShippingListRequest) (*shippinglistv1.GetShippingListResponse, error) {
	details, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*shippinglistv1.ShippingListDetails, error) {
		queries := models.New(tx)
		row, err := queries.GetShippingList(ctx, request.GetShippingListId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrShippingListNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get shipping list: %w", err)
		}
		return s.shippingListDetailsFromRow(ctx, queries, row)
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.GetShippingListResponse{ShippingList: details}, nil
}
