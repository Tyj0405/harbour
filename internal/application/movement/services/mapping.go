package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func movementTypeFromDatabase(value string) (typesv1.ShippingMovementType, error) {
	switch value {
	case "onloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING, nil
	case "unloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING, nil
	default:
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNSPECIFIED,
			fmt.Errorf("%w: %q", ErrInvalidMovementType, value)
	}
}

func loadShippingMovementItems(ctx context.Context, queries *models.Queries, movementIDs []int64) (map[string][]*typesv1.CargoReference, error) {
	rows, err := queries.ListShippingMovementCargoReferencesBatch(ctx, movementIDs)
	if err != nil {
		return nil, fmt.Errorf("list shipping movement cargos: %w", err)
	}
	result := make(map[string][]*typesv1.CargoReference)
	for _, row := range rows {
		key := fmt.Sprintf("%s:%d", row.MovementType, row.MovementID)
		result[key] = append(result[key], &typesv1.CargoReference{Id: row.CargoID, Name: row.CargoName})
	}
	return result, nil
}

func movementSummaryFromRow(row *models.ListShippingMovementsRow, items map[string][]*typesv1.CargoReference) (*shippingmovementv1.ShippingMovementSummary, error) {
	movementType, err := movementTypeFromDatabase(row.MovementType)
	if err != nil {
		return nil, err
	}
	created := timestamppb.New(row.CreatedAt)
	if err := created.CheckValid(); err != nil {
		return nil, fmt.Errorf("shipping movement %d has an invalid created time: %w", row.MovementID, err)
	}
	key := fmt.Sprintf("%s:%d", row.MovementType, row.MovementID)
	return &shippingmovementv1.ShippingMovementSummary{
		ShippingMovement: &typesv1.ShippingMovement{
			Id:              row.MovementID,
			MovementType:    movementType,
			ShippingLabelId: row.ShippingLabelID,
			Vessel:          &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName},
			Remarks:         row.Remarks,
			CreatedAt:       created,
		},
		Items:         items[key],
		EvidenceCount: uint32(row.EvidenceCount),
	}, nil
}

// DetailsForShippingList reads movement details within the caller's transaction.
func (s *ShippingMovementService) DetailsForShippingList(ctx context.Context, queries *models.Queries, shippingListID int64) ([]*shippingmovementv1.ShippingMovementDetails, error) {
	result := make([]*shippingmovementv1.ShippingMovementDetails, 0, 2)
	onloading, err := queries.GetOnloadingMovement(ctx, shippingListID)
	if err == nil {
		details, err := onloadingMovementDetails(ctx, queries, onloading)
		if err != nil {
			return nil, err
		}
		result = append(result, details)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get onloading movement: %w", err)
	}
	unloading, err := queries.GetUnloadingMovement(ctx, shippingListID)
	if err == nil {
		details, err := unloadingMovementDetails(ctx, queries, unloading)
		if err != nil {
			return nil, err
		}
		result = append(result, details)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get unloading movement: %w", err)
	}
	return result, nil
}

func onloadingMovementDetails(ctx context.Context, queries *models.Queries, row *models.GetOnloadingMovementRow) (*shippingmovementv1.ShippingMovementDetails, error) {
	itemRows, err := queries.ListOnloadingMovementItems(ctx, row.ShippingLabelID)
	if err != nil {
		return nil, fmt.Errorf("list onloading items: %w", err)
	}
	imageRows, err := queries.ListOnloadingMovementItemImages(ctx, row.ShippingLabelID)
	if err != nil {
		return nil, fmt.Errorf("list onloading item images: %w", err)
	}
	images := make(map[int64][]*typesv1.ImageEvidenceReference)
	for _, image := range imageRows {
		images[image.MovementItemID] = append(images[image.MovementItemID], &typesv1.ImageEvidenceReference{
			File: &typesv1.FileReference{
				Id:       image.FileID,
				Filename: image.Filename,
				Url:      image.Url,
				Mimetype: image.Mimetype,
				SizeKb:   image.SizeKb,
			},
			Remarks: image.Remarks,
		})
	}
	items := make([]*typesv1.ShippingMovementItem, 0, len(itemRows))
	for _, item := range itemRows {
		items = append(items, &typesv1.ShippingMovementItem{
			Id:      item.ID,
			Cargo:   &typesv1.CargoReference{Id: item.CargoID, Name: item.CargoName},
			Remarks: item.Remarks,
			Images:  images[item.ID],
		})
	}
	created := timestamppb.New(row.CreatedAt)
	if err := created.CheckValid(); err != nil {
		return nil, fmt.Errorf("onloading movement %d has an invalid created time: %w", row.ShippingLabelID, err)
	}
	return &shippingmovementv1.ShippingMovementDetails{
		ShippingMovement: &typesv1.ShippingMovement{
			Id:              row.ShippingLabelID,
			MovementType:    typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING,
			ShippingLabelId: row.ShippingLabelID,
			Vessel:          &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName},
			Remarks:         row.Remarks,
			CreatedAt:       created,
		},
		Items: items,
	}, nil
}

func unloadingMovementDetails(ctx context.Context, queries *models.Queries, row *models.GetUnloadingMovementRow) (*shippingmovementv1.ShippingMovementDetails, error) {
	itemRows, err := queries.ListUnloadingMovementItems(ctx, row.ShippingLabelID)
	if err != nil {
		return nil, fmt.Errorf("list unloading items: %w", err)
	}
	imageRows, err := queries.ListUnloadingMovementItemImages(ctx, row.ShippingLabelID)
	if err != nil {
		return nil, fmt.Errorf("list unloading item images: %w", err)
	}
	images := make(map[int64][]*typesv1.ImageEvidenceReference)
	for _, image := range imageRows {
		images[image.MovementItemID] = append(images[image.MovementItemID], &typesv1.ImageEvidenceReference{
			File: &typesv1.FileReference{
				Id:       image.FileID,
				Filename: image.Filename,
				Url:      image.Url,
				Mimetype: image.Mimetype,
				SizeKb:   image.SizeKb,
			},
			Remarks: image.Remarks,
		})
	}
	items := make([]*typesv1.ShippingMovementItem, 0, len(itemRows))
	for _, item := range itemRows {
		items = append(items, &typesv1.ShippingMovementItem{
			Id:      item.ID,
			Cargo:   &typesv1.CargoReference{Id: item.CargoID, Name: item.CargoName},
			Remarks: item.Remarks,
			Images:  images[item.ID],
		})
	}
	created := timestamppb.New(row.CreatedAt)
	if err := created.CheckValid(); err != nil {
		return nil, fmt.Errorf("unloading movement %d has an invalid created time: %w", row.ShippingLabelID, err)
	}
	return &shippingmovementv1.ShippingMovementDetails{
		ShippingMovement: &typesv1.ShippingMovement{
			Id:              row.ShippingLabelID,
			MovementType:    typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING,
			ShippingLabelId: row.ShippingLabelID,
			Vessel:          &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName},
			Remarks:         row.Remarks,
			CreatedAt:       created,
		},
		Items: items,
	}, nil
}
