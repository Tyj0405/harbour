package services

import (
	"context"
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func createMovement(
	ctx context.Context,
	queries *models.Queries,
	shippingListID int64,
	movementType typesv1.ShippingMovementType,
	vesselID int64,
	remarks *string,
	items []*shippingmovementv1.AttachedShippingMovementItem,
) error {
	cargoIDs := make([]int64, 0, len(items))
	itemRemarks := make([]string, 0, len(items))
	itemRemarksPresent := make([]bool, 0, len(items))
	for _, item := range items {
		cargoIDs = append(cargoIDs, item.GetCargoId())
		itemRemarks = append(itemRemarks, item.GetRemarks())
		itemRemarksPresent = append(itemRemarksPresent, item.Remarks != nil)
	}

	itemIDsByCargo := make(map[int64]int64, len(items))
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		header, err := queries.CreateOnloadingMovement(ctx, &models.CreateOnloadingMovementParams{
			ShippingLabelID: shippingListID,
			VesselID:        vesselID,
			Remarks:         remarks,
		})
		if err != nil {
			return fmt.Errorf("create onloading movement: %w", movementConstraintError(err))
		}
		if header.DeletedAt != nil {
			if err := queries.RestartDeletedOnloadingMovement(ctx, &models.RestartDeletedOnloadingMovementParams{
				ShippingLabelID: shippingListID,
				VesselID:        vesselID,
				Remarks:         remarks,
			}); err != nil {
				return fmt.Errorf("restart deleted onloading movement: %w", movementConstraintError(err))
			}
		} else if header.VesselID != vesselID {
			return ErrMovementVesselMismatch
		}
		createdItems, err := queries.CreateOnloadingMovementItemsBatch(ctx, &models.CreateOnloadingMovementItemsBatchParams{
			ShippingLabelID: shippingListID,
			CargoIds:        cargoIDs,
			Remarks:         itemRemarks,
			RemarksPresent:  itemRemarksPresent,
		})
		if err != nil {
			return fmt.Errorf("create onloading items: %w", movementConstraintError(err))
		}
		for _, item := range createdItems {
			itemIDsByCargo[item.CargoID] = item.ID
		}
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		header, err := queries.CreateUnloadingMovement(ctx, &models.CreateUnloadingMovementParams{
			ShippingLabelID: shippingListID,
			VesselID:        vesselID,
			Remarks:         remarks,
		})
		if err != nil {
			return fmt.Errorf("create unloading movement: %w", movementConstraintError(err))
		}
		if header.DeletedAt != nil {
			if err := queries.RestartDeletedUnloadingMovement(ctx, &models.RestartDeletedUnloadingMovementParams{
				ShippingLabelID: shippingListID,
				VesselID:        vesselID,
				Remarks:         remarks,
			}); err != nil {
				return fmt.Errorf("restart deleted unloading movement: %w", movementConstraintError(err))
			}
		} else if header.VesselID != vesselID {
			return ErrMovementVesselMismatch
		}
		createdItems, err := queries.CreateUnloadingMovementItemsBatch(ctx, &models.CreateUnloadingMovementItemsBatchParams{
			ShippingLabelID: shippingListID,
			CargoIds:        cargoIDs,
			Remarks:         itemRemarks,
			RemarksPresent:  itemRemarksPresent,
		})
		if err != nil {
			return fmt.Errorf("create unloading items: %w", movementConstraintError(err))
		}
		for _, item := range createdItems {
			itemIDsByCargo[item.CargoID] = item.ID
		}
	default:
		return ErrInvalidMovementType
	}

	images := common.ImageAttachmentBatch{}
	for _, item := range items {
		images.Add(itemIDsByCargo[item.GetCargoId()], item.GetImages())
	}
	if len(images.FileIDs) == 0 {
		return nil
	}
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		if err := queries.UpsertOnloadingMovementItemImagesBatch(ctx, &models.UpsertOnloadingMovementItemImagesBatchParams{
			ItemIds:        images.ItemIDs,
			FileIds:        images.FileIDs,
			Remarks:        images.Remarks,
			RemarksPresent: images.RemarksPresent,
		}); err != nil {
			return fmt.Errorf("attach files to onloading items: %w", movementConstraintError(err))
		}
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		if err := queries.UpsertUnloadingMovementItemImagesBatch(ctx, &models.UpsertUnloadingMovementItemImagesBatchParams{
			ItemIds:        images.ItemIDs,
			FileIds:        images.FileIDs,
			Remarks:        images.Remarks,
			RemarksPresent: images.RemarksPresent,
		}); err != nil {
			return fmt.Errorf("attach files to unloading items: %w", movementConstraintError(err))
		}
	}
	return nil
}

func deleteMovement(ctx context.Context, queries *models.Queries, shippingListID int64, movementType typesv1.ShippingMovementType, requireExisting bool) error {
	var deletedRows int64
	var err error
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		deletedRows, err = queries.DeleteOnloadingMovement(ctx, shippingListID)
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		deletedRows, err = queries.DeleteUnloadingMovement(ctx, shippingListID)
	default:
		return ErrInvalidMovementType
	}
	if err != nil {
		return fmt.Errorf("delete shipping movement: %w", err)
	}
	if requireExisting && deletedRows == 0 {
		return ErrShippingMovementNotFound
	}
	return nil
}

func updateMovementInfo(ctx context.Context, queries *models.Queries, shippingListID int64, movementType typesv1.ShippingMovementType, info *shippingmovementv1.UpdateShippingMovementInfo) error {
	var updatedRows int64
	var err error
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		updatedRows, err = queries.UpdateOnloadingMovementInfo(ctx, &models.UpdateOnloadingMovementInfoParams{
			UpdateVessel:    info.VesselId != nil,
			VesselID:        info.GetVesselId(),
			UpdateRemarks:   info.Remarks != nil,
			Remarks:         info.Remarks,
			ShippingLabelID: shippingListID,
		})
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		updatedRows, err = queries.UpdateUnloadingMovementInfo(ctx, &models.UpdateUnloadingMovementInfoParams{
			UpdateVessel:    info.VesselId != nil,
			VesselID:        info.GetVesselId(),
			UpdateRemarks:   info.Remarks != nil,
			Remarks:         info.Remarks,
			ShippingLabelID: shippingListID,
		})
	default:
		return ErrInvalidMovementType
	}
	if err != nil {
		return fmt.Errorf("update shipping movement: %w", movementConstraintError(err))
	}
	if updatedRows == 0 {
		return ErrShippingMovementNotFound
	}
	return nil
}

func updateMovementItem(ctx context.Context, queries *models.Queries, itemID int64, movementType typesv1.ShippingMovementType, itemCargoID *int64, remarks *string, images []*typesv1.ImageEvidenceAttachment) error {
	var updatedRows int64
	var err error
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		updatedRows, err = queries.UpdateOnloadingMovementItem(ctx, &models.UpdateOnloadingMovementItemParams{
			UpdateCargo:   itemCargoID != nil,
			CargoID:       valueOrZero(itemCargoID),
			UpdateRemarks: remarks != nil,
			Remarks:       remarks,
			ItemID:        itemID,
		})
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		updatedRows, err = queries.UpdateUnloadingMovementItem(ctx, &models.UpdateUnloadingMovementItemParams{
			UpdateCargo:   itemCargoID != nil,
			CargoID:       valueOrZero(itemCargoID),
			UpdateRemarks: remarks != nil,
			Remarks:       remarks,
			ItemID:        itemID,
		})
	default:
		return ErrInvalidMovementType
	}
	if err != nil {
		return fmt.Errorf("update shipping movement item: %w", movementConstraintError(err))
	}
	if updatedRows == 0 {
		return ErrShippingItemNotFound
	}
	imageBatch := common.ImageAttachmentBatch{}
	imageBatch.Add(itemID, images)
	if len(imageBatch.FileIDs) == 0 {
		return nil
	}
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		err = queries.UpsertOnloadingMovementItemImagesBatch(ctx, &models.UpsertOnloadingMovementItemImagesBatchParams{
			ItemIds:        imageBatch.ItemIDs,
			FileIds:        imageBatch.FileIDs,
			Remarks:        imageBatch.Remarks,
			RemarksPresent: imageBatch.RemarksPresent,
		})
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		err = queries.UpsertUnloadingMovementItemImagesBatch(ctx, &models.UpsertUnloadingMovementItemImagesBatchParams{
			ItemIds:        imageBatch.ItemIDs,
			FileIds:        imageBatch.FileIDs,
			Remarks:        imageBatch.Remarks,
			RemarksPresent: imageBatch.RemarksPresent,
		})
	}
	if err != nil {
		return fmt.Errorf("attach files to shipping movement item: %w", movementConstraintError(err))
	}
	return nil
}

func removeMovementItem(ctx context.Context, queries *models.Queries, itemID int64, movementType typesv1.ShippingMovementType) error {
	var deletedRows int64
	var err error
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		if err := queries.DeleteOnloadingMovementItemImages(ctx, itemID); err != nil {
			return fmt.Errorf("delete onloading item images: %w", err)
		}
		deletedRows, err = queries.DeleteOnloadingMovementItem(ctx, itemID)
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		if err := queries.DeleteUnloadingMovementItemImages(ctx, itemID); err != nil {
			return fmt.Errorf("delete unloading item images: %w", err)
		}
		deletedRows, err = queries.DeleteUnloadingMovementItem(ctx, itemID)
	default:
		return ErrInvalidMovementType
	}
	if err != nil {
		return fmt.Errorf("delete shipping movement item: %w", err)
	}
	if deletedRows == 0 {
		return ErrShippingItemNotFound
	}
	return nil
}

func removeMovementItemImage(ctx context.Context, queries *models.Queries, itemID, fileID int64, movementType typesv1.ShippingMovementType) error {
	var deletedRows int64
	var err error
	switch movementType {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		deletedRows, err = queries.DeleteOnloadingMovementItemImage(ctx, &models.DeleteOnloadingMovementItemImageParams{ItemID: itemID, FileID: fileID})
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		deletedRows, err = queries.DeleteUnloadingMovementItemImage(ctx, &models.DeleteUnloadingMovementItemImageParams{ItemID: itemID, FileID: fileID})
	default:
		return ErrInvalidMovementType
	}
	if err != nil {
		return fmt.Errorf("delete shipping movement item image: %w", err)
	}
	if deletedRows == 0 {
		return ErrShippingItemImageNotFound
	}
	return nil
}

func valueOrZero(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
