package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ShippingMovementService) ListShippingMovementVessels(ctx context.Context, tenantID int64) (*shippingmovementv1.ListShippingMovementVesselsResponse, error) {
	return s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*shippingmovementv1.ListShippingMovementVesselsResponse, error) {
		rows, err := models.New(tx).ListShippingMovementVessels(ctx)
		if err != nil {
			return nil, fmt.Errorf("list vessels for shipping movement: %w", err)
		}
		vessels := make([]*typesv1.VesselReference, 0, len(rows))
		for _, row := range rows {
			vessels = append(vessels, &typesv1.VesselReference{Id: row.ID, Name: row.Name})
		}
		return &shippingmovementv1.ListShippingMovementVesselsResponse{Vessels: vessels}, nil
	})
}
