package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *ShippingListService) UpdateShippingListItem(ctx context.Context, tenantID int64, request *shippinglistv1.UpdateShippingListItemRequest) (*shippinglistv1.UpdateShippingListItemResponse, error) {
	item := request.GetItem()
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		updatedRows, err := queries.UpdateShippingListItem(ctx, &models.UpdateShippingListItemParams{
			UpdateCargo:   item.CargoId != nil,
			CargoID:       item.GetCargoId(),
			UpdateRemarks: item.Remarks != nil,
			Remarks:       item.Remarks,
			ItemID:        request.GetId(),
		})
		if err != nil {
			return nil, fmt.Errorf("update shipping item: %w", shippingConstraintError(err))
		}
		if updatedRows == 0 {
			return nil, ErrShippingItemNotFound
		}
		images := common.ImageAttachmentBatch{}
		images.Add(request.GetId(), item.GetImages())
		if len(images.FileIDs) > 0 {
			if err := queries.UpsertShippingListItemImagesBatch(ctx, &models.UpsertShippingListItemImagesBatchParams{
				ItemIds:        images.ItemIDs,
				FileIds:        images.FileIDs,
				Remarks:        images.Remarks,
				RemarksPresent: images.RemarksPresent,
			}); err != nil {
				return nil, fmt.Errorf("attach files to shipping item: %w", shippingConstraintError(err))
			}
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.UpdateShippingListItemResponse{}, nil
}
