package services

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type shippingListRelations struct {
	routes map[int64][]*typesv1.ShippingRoute
	cargos map[int64][]*typesv1.CargoReference
}

func loadShippingListRelations(ctx context.Context, queries *models.Queries, shippingListIDs []int64) (*shippingListRelations, error) {
	result := &shippingListRelations{
		routes: make(map[int64][]*typesv1.ShippingRoute, len(shippingListIDs)),
		cargos: make(map[int64][]*typesv1.CargoReference, len(shippingListIDs)),
	}
	routeRows, err := queries.ListShippingListRoutesBatch(ctx, shippingListIDs)
	if err != nil {
		return nil, fmt.Errorf("list shipping routes: %w", err)
	}
	for _, route := range routeRows {
		result.routes[route.ShippingLabelID] = append(result.routes[route.ShippingLabelID], &typesv1.ShippingRoute{
			OrderNo:  route.OrderNo,
			Address:  &typesv1.AddressReference{Id: route.AddressID, FormattedAddress: route.FormattedAddress},
			Callsign: route.Callsign,
		})
	}
	cargoRows, err := queries.ListShippingListCargoReferencesBatch(ctx, shippingListIDs)
	if err != nil {
		return nil, fmt.Errorf("list shipping cargos: %w", err)
	}
	for _, cargo := range cargoRows {
		result.cargos[cargo.ShippingLabelID] = append(result.cargos[cargo.ShippingLabelID], &typesv1.CargoReference{
			Id: cargo.CargoID, Name: cargo.CargoName,
		})
	}
	return result, nil
}

func shippingListInfo(
	id, portID int64,
	portName string,
	companyID int64,
	companyName string,
	shippingCompanyID int64,
	shippingCompanyName string,
	remarks *string,
	createdAt time.Time,
	routes []*typesv1.ShippingRoute,
) (*typesv1.ShippingList, error) {
	created := timestamppb.New(createdAt)
	if err := created.CheckValid(); err != nil {
		return nil, fmt.Errorf("shipping list %d has an invalid created time: %w", id, err)
	}
	return &typesv1.ShippingList{
		Id:              id,
		Port:            &typesv1.LocationReference{Id: portID, Name: portName},
		Company:         &typesv1.CompanyReference{Id: companyID, Name: companyName},
		ShippingCompany: &typesv1.CompanyReference{Id: shippingCompanyID, Name: shippingCompanyName},
		Remarks:         remarks,
		CreatedAt:       created,
		Routes:          routes,
	}, nil
}

func shippingListSummaryFromRow(row *models.ListShippingListsRow, relations *shippingListRelations) (*shippinglistv1.ShippingListSummary, error) {
	info, err := shippingListInfo(
		row.ID, row.PortID, row.PortName, row.CompanyID, row.CompanyName,
		row.ShippingCompanyID, row.ShippingCompanyName, row.Remarks, row.CreatedAt,
		relations.routes[row.ID],
	)
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.ShippingListSummary{
		Info:          info,
		Cargos:        relations.cargos[row.ID],
		EvidenceCount: uint32(row.EvidenceCount),
	}, nil
}

func (s *ShippingListService) shippingListDetailsFromRow(ctx context.Context, queries *models.Queries, row *models.GetShippingListRow) (*shippinglistv1.ShippingListDetails, error) {
	relations, err := loadShippingListRelations(ctx, queries, []int64{row.ID})
	if err != nil {
		return nil, err
	}
	info, err := shippingListInfo(
		row.ID, row.PortID, row.PortName, row.CompanyID, row.CompanyName,
		row.ShippingCompanyID, row.ShippingCompanyName, row.Remarks, row.CreatedAt,
		relations.routes[row.ID],
	)
	if err != nil {
		return nil, err
	}
	itemRows, err := queries.ListShippingListItems(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping items: %w", err)
	}
	imageRows, err := queries.ListShippingListItemImages(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping item images: %w", err)
	}
	images := make(map[int64][]*typesv1.ImageEvidenceReference)
	for _, image := range imageRows {
		images[image.ShippingListItemID] = append(images[image.ShippingListItemID], &typesv1.ImageEvidenceReference{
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
	items := make([]*typesv1.ShippingListItem, 0, len(itemRows))
	for _, item := range itemRows {
		items = append(items, &typesv1.ShippingListItem{
			Id:      item.ID,
			Cargo:   &typesv1.CargoReference{Id: item.CargoID, Name: item.CargoName},
			Remarks: item.Remarks,
			Images:  images[item.ID],
		})
	}
	movements, err := s.movement.DetailsForShippingList(ctx, queries, row.ID)
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.ShippingListDetails{Info: info, Items: items, Movements: movements}, nil
}
