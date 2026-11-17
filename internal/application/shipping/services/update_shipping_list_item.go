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
	if _, err := common.AttachmentFileIDs(item.GetImages()); err != nil {
		return nil, err
	}
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		if item.CargoId != nil {
			exists, err := queries.ShippingListCargosExist(ctx, []int64{item.GetCargoId()})
			if err != nil {
				return struct{}{}, fmt.Errorf("check shipping cargo: %w", err)
			}
			if !exists {
				return struct{}{}, ErrCargoNotFound
			}
		}
		if err := common.ValidateFiles(ctx, queries, item.GetImages()); err != nil {
			return struct{}{}, err
		}
		updatedRows, err := queries.UpdateShippingListItem(ctx, &models.UpdateShippingListItemParams{
			UpdateCargo:   item.CargoId != nil,
			CargoID:       item.GetCargoId(),
			UpdateRemarks: item.Remarks != nil,
			Remarks:       item.Remarks,
			ItemID:        request.GetId(),
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("update shipping item: %w", err)
		}
		if updatedRows == 0 {
			return struct{}{}, ErrShippingItemNotFound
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
				return struct{}{}, fmt.Errorf("attach files to shipping item: %w", err)
			}
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.UpdateShippingListItemResponse{}, nil
}
