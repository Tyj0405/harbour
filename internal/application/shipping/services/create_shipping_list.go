package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *ShippingListService) CreateShippingList(ctx context.Context, tenantID int64, request *shippinglistv1.CreateShippingListRequest) (*shippinglistv1.CreateShippingListResponse, error) {
	info := request.GetInfo()
	cargoIDs := make([]int64, 0, len(info.GetItems()))
	addressIDs := make([]int64, 0, len(info.GetRoutes()))
	routeOrderNos := make([]int32, 0, len(info.GetRoutes()))
	routeCallsigns := make([]string, 0, len(info.GetRoutes()))
	routeCallsignPresent := make([]bool, 0, len(info.GetRoutes()))
	automaticItems := models.CreateShippingListItemsBatchParams{}
	manualItems := models.CreateShippingListItemsWithIDsBatchParams{}
	fileIDs := make([]int64, 0)
	routeOrders := make(map[int32]struct{}, len(info.GetRoutes()))
	for _, route := range info.GetRoutes() {
		if _, duplicate := routeOrders[route.GetOrderNo()]; duplicate {
			return nil, ErrDuplicateRouteOrder
		}
		routeOrders[route.GetOrderNo()] = struct{}{}
		addressIDs = append(addressIDs, route.GetAddressId())
		routeOrderNos = append(routeOrderNos, route.GetOrderNo())
		routeCallsigns = append(routeCallsigns, route.GetCallsign())
		routeCallsignPresent = append(routeCallsignPresent, route.Callsign != nil)
	}
	for _, item := range info.GetItems() {
		cargoIDs = append(cargoIDs, item.GetCargoId())
		if item.Id != nil {
			manualItems.ItemIds = append(manualItems.ItemIds, item.GetId())
			manualItems.CargoIds = append(manualItems.CargoIds, item.GetCargoId())
			manualItems.Remarks = append(manualItems.Remarks, item.GetRemarks())
			manualItems.RemarksPresent = append(manualItems.RemarksPresent, item.Remarks != nil)
		} else {
			automaticItems.CargoIds = append(automaticItems.CargoIds, item.GetCargoId())
			automaticItems.Remarks = append(automaticItems.Remarks, item.GetRemarks())
			automaticItems.RemarksPresent = append(automaticItems.RemarksPresent, item.Remarks != nil)
		}
		itemFileIDs, err := common.AttachmentFileIDs(item.GetImages())
		if err != nil {
			return nil, err
		}
		fileIDs = append(fileIDs, itemFileIDs...)
	}
	if duplicateIDs(cargoIDs) {
		return nil, ErrDuplicateCargo
	}
	if duplicateIDs(manualItems.ItemIds) {
		return nil, ErrDuplicateShippingItemID
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)
		references, err := queries.ShippingListReferencesExist(ctx, &models.ShippingListReferencesExistParams{
			PortID:            info.GetPortId(),
			CompanyID:         info.GetCompanyId(),
			ShippingCompanyID: info.GetShippingCompanyId(),
		})
		if err != nil {
			return 0, fmt.Errorf("check shipping list references: %w", err)
		}
		if !references.PortExists {
			return 0, ErrPortNotFound
		}
		if !references.CompanyExists {
			return 0, ErrCompanyNotFound
		}
		if !references.ShippingCompanyExists {
			return 0, ErrShippingCompanyNotFound
		}
		cargosExist, err := queries.ShippingListCargosExist(ctx, cargoIDs)
		if err != nil {
			return 0, fmt.Errorf("check shipping cargos: %w", err)
		}
		if !cargosExist {
			return 0, ErrCargoNotFound
		}
		addressesExist, err := queries.ShippingRouteAddressesExist(ctx, addressIDs)
		if err != nil {
			return 0, fmt.Errorf("check shipping route addresses: %w", err)
		}
		if !addressesExist {
			return 0, ErrAddressNotFound
		}
		if err := common.ValidateFileIDs(ctx, queries, fileIDs); err != nil {
			return 0, err
		}

		shippingListID, err := queries.CreateShippingList(ctx, &models.CreateShippingListParams{
			PortID:            info.GetPortId(),
			CompanyID:         info.GetCompanyId(),
			ShippingCompanyID: info.GetShippingCompanyId(),
			Remarks:           info.Remarks,
		})
		if err != nil {
			return 0, fmt.Errorf("create shipping list: %w", err)
		}
		if len(routeOrderNos) > 0 {
			if err := queries.CreateShippingRoutesBatch(ctx, &models.CreateShippingRoutesBatchParams{
				ShippingLabelID: shippingListID,
				OrderNos:        routeOrderNos,
				AddressIds:      addressIDs,
				Callsigns:       routeCallsigns,
				CallsignPresent: routeCallsignPresent,
			}); err != nil {
				return 0, fmt.Errorf("create shipping routes: %w", err)
			}
		}
		itemIDsByCargo := make(map[int64]int64, len(cargoIDs))
		if len(manualItems.ItemIds) > 0 {
			// Keep automatic inserts from taking a manual ID before the sequence is advanced.
			if err := queries.LockShippingListItemsForManualIDs(ctx); err != nil {
				return 0, fmt.Errorf("lock shipping items for manual IDs: %w", err)
			}
			manualItems.ShippingLabelID = shippingListID
			createdItems, err := queries.CreateShippingListItemsWithIDsBatch(ctx, &manualItems)
			if err != nil {
				return 0, fmt.Errorf("create shipping cargo items with IDs: %w", err)
			}
			if len(createdItems) != len(manualItems.ItemIds) {
				return 0, ErrShippingItemIDInUse
			}
			for _, item := range createdItems {
				itemIDsByCargo[item.CargoID] = item.ID
			}
			if err := queries.AdvanceShippingListItemIDSequence(ctx); err != nil {
				return 0, fmt.Errorf("advance shipping item ID sequence: %w", err)
			}
		}
		if len(automaticItems.CargoIds) > 0 {
			automaticItems.ShippingLabelID = shippingListID
			createdItems, err := queries.CreateShippingListItemsBatch(ctx, &automaticItems)
			if err != nil {
				return 0, fmt.Errorf("create shipping cargo items: %w", err)
			}
			for _, item := range createdItems {
				itemIDsByCargo[item.CargoID] = item.ID
			}
		}
		images := common.ImageAttachmentBatch{}
		for _, item := range info.GetItems() {
			images.Add(itemIDsByCargo[item.GetCargoId()], item.GetImages())
		}
		if len(images.FileIDs) > 0 {
			if err := queries.UpsertShippingListItemImagesBatch(ctx, &models.UpsertShippingListItemImagesBatchParams{
				ItemIds:        images.ItemIDs,
				FileIds:        images.FileIDs,
				Remarks:        images.Remarks,
				RemarksPresent: images.RemarksPresent,
			}); err != nil {
				return 0, fmt.Errorf("attach files to shipping items: %w", err)
			}
		}
		return shippingListID, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.CreateShippingListResponse{CreatedId: createdID}, nil
}
