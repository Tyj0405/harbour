package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ContainerService) ListContainerSizes(ctx context.Context, tenantID int64) (*containerv1.ListContainerSizesResponse, error) {
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ContainerStandardizedSize, error) {
		result, err := models.New(tx).ListContainerSizes(ctx)
		if err != nil {
			return nil, fmt.Errorf("list container sizes: %w", err)
		}
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	results := make([]*typesv1.ContainerStandardizedSize, 0, len(rows))
	for _, row := range rows {
		results = append(results, &typesv1.ContainerStandardizedSize{
			Id:       row.ID,
			WidthFt:  row.WidthFt,
			LengthFt: row.LengthFt,
			HeightFt: row.HeightFt,
		})
	}
	return &containerv1.ListContainerSizesResponse{Results: results}, nil
}
