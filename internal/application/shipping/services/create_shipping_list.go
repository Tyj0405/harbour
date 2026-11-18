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
	items := models.CreateShippingListItemsBatchParams{}
	for _, route := range info.GetRoutes() {
		addressIDs = append(addressIDs, route.GetAddressId())
		routeOrderNos = append(routeOrderNos, route.GetOrderNo())
		routeCallsigns = append(routeCallsigns, route.GetCallsign())
		routeCallsignPresent = append(routeCallsignPresent, route.Callsign != nil)
	}
	for _, item := range info.GetItems() {
		cargoIDs = append(cargoIDs, item.GetCargoId())
		items.CargoIds = append(items.CargoIds, item.GetCargoId())
		items.Remarks = append(items.Remarks, item.GetRemarks())
		items.RemarksPresent = append(items.RemarksPresent, item.Remarks != nil)
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)
		shippingListID, err := queries.CreateShippingList(ctx, &models.CreateShippingListParams{
			PortID:            info.GetPortId(),
			CompanyID:         info.GetCompanyId(),
			ShippingCompanyID: info.GetShippingCompanyId(),
			Remarks:           info.Remarks,
		})
		if err != nil {
			return 0, fmt.Errorf("create shipping list: %w", shippingConstraintError(err))
		}
		if len(routeOrderNos) > 0 {
			if err := queries.CreateShippingRoutesBatch(ctx, &models.CreateShippingRoutesBatchParams{
				ShippingLabelID: shippingListID,
				OrderNos:        routeOrderNos,
				AddressIds:      addressIDs,
				Callsigns:       routeCallsigns,
				CallsignPresent: routeCallsignPresent,
			}); err != nil {
				return 0, fmt.Errorf("create shipping routes: %w", shippingConstraintError(err))
			}
		}
		itemIDsByCargo := make(map[int64]int64, len(cargoIDs))
		if len(items.CargoIds) > 0 {
			items.ShippingLabelID = shippingListID
			createdItems, err := queries.CreateShippingListItemsBatch(ctx, &items)
			if err != nil {
				return 0, fmt.Errorf("create shipping cargo items: %w", shippingConstraintError(err))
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
				return 0, fmt.Errorf("attach files to shipping items: %w", shippingConstraintError(err))
			}
		}
		return shippingListID, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.CreateShippingListResponse{CreatedId: createdID}, nil
}
