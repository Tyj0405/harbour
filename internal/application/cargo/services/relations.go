package services

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type cargoRelations struct {
	companies  map[int64][]*typesv1.CompanyReference
	containers map[int64][]*typesv1.CargoContainer
	movements  map[int64][]*shippingmovementv1.ShippingMovementSummary
}

func listCargoRelationsBatch(ctx context.Context, queries *models.Queries, cargoIDs []int64) (*cargoRelations, error) {
	result := &cargoRelations{
		companies:  make(map[int64][]*typesv1.CompanyReference, len(cargoIDs)),
		containers: make(map[int64][]*typesv1.CargoContainer, len(cargoIDs)),
		movements:  make(map[int64][]*shippingmovementv1.ShippingMovementSummary, len(cargoIDs)),
	}
	companyRows, err := queries.ListCargoCompanyReferencesBatch(ctx, cargoIDs)
	if err != nil {
		return nil, fmt.Errorf("list cargo companies: %w", err)
	}
	for _, row := range companyRows {
		result.companies[row.CargoID] = append(result.companies[row.CargoID], &typesv1.CompanyReference{
			Id: row.CompanyID, Name: row.CompanyName,
		})
	}
	containerRows, err := queries.ListCargoContainersBatch(ctx, cargoIDs)
	if err != nil {
		return nil, fmt.Errorf("list cargo containers: %w", err)
	}
	for _, row := range containerRows {
		result.containers[row.CargoID] = append(result.containers[row.CargoID], &typesv1.CargoContainer{
			Id:  row.ContainerID,
			Cin: row.Cin,
			Size: &typesv1.ContainerStandardizedSize{
				Id: row.SizeID, WidthFt: row.WidthFt, LengthFt: row.LengthFt, HeightFt: row.HeightFt,
			},
		})
	}
	movementRows, err := queries.ListCargoShippingMovementItemsBatch(ctx, cargoIDs)
	if err != nil {
		return nil, fmt.Errorf("list cargo shipping movements: %w", err)
	}
	movementByKey := make(map[int64]map[string]*shippingmovementv1.ShippingMovementSummary, len(cargoIDs))
	movementOrder := make(map[int64][]string, len(cargoIDs))
	for _, row := range movementRows {
		key := fmt.Sprintf("%s:%d", row.MovementType, row.MovementID)
		byKey := movementByKey[row.RequestedCargoID]
		if byKey == nil {
			byKey = make(map[string]*shippingmovementv1.ShippingMovementSummary)
			movementByKey[row.RequestedCargoID] = byKey
		}
		movement := byKey[key]
		if movement == nil {
			movementType, err := shippingMovementTypeFromDatabase(row.MovementType)
			if err != nil {
				return nil, err
			}
			createdAt := timestamppb.New(row.CreatedAt)
			if err := createdAt.CheckValid(); err != nil {
				return nil, fmt.Errorf("shipping movement %d has invalid created time: %w", row.MovementID, err)
			}
			movement = &shippingmovementv1.ShippingMovementSummary{
				ShippingMovement: &typesv1.ShippingMovement{
					Id: row.MovementID, MovementType: movementType, ShippingLabelId: row.ShippingLabelID,
					Vessel:  &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName},
					Remarks: row.Remarks, CreatedAt: createdAt,
				},
				EvidenceCount: uint32(row.EvidenceCount),
			}
			byKey[key] = movement
			movementOrder[row.RequestedCargoID] = append(movementOrder[row.RequestedCargoID], key)
		}
		movement.Items = append(movement.Items, &typesv1.CargoReference{Id: row.ItemCargoID, Name: row.ItemCargoName})
	}
	for cargoID, keys := range movementOrder {
		for _, key := range keys {
			result.movements[cargoID] = append(result.movements[cargoID], movementByKey[cargoID][key])
		}
	}
	return result, nil
}

func listCargoCompanies(ctx context.Context, queries *models.Queries, cargoID int64) ([]*typesv1.CompanyReference, error) {
	rows, err := queries.ListCargoCompanies(ctx, cargoID)
	if err != nil {
		return nil, fmt.Errorf("list cargo companies: %w", err)
	}
	result := make([]*typesv1.CompanyReference, 0, len(rows))
	for _, row := range rows {
		result = append(result, &typesv1.CompanyReference{Id: row.ID, Name: row.Name})
	}
	return result, nil
}

func listCargoContainers(ctx context.Context, queries *models.Queries, cargoID int64) ([]*typesv1.CargoContainer, error) {
	rows, err := queries.ListCargoContainers(ctx, cargoID)
	if err != nil {
		return nil, fmt.Errorf("list cargo containers: %w", err)
	}
	result := make([]*typesv1.CargoContainer, 0, len(rows))
	for _, row := range rows {
		result = append(result, cargoContainerFromRow(row))
	}
	return result, nil
}

func listShippingMovements(ctx context.Context, queries *models.Queries, cargoID int64) ([]*shippingmovementv1.ShippingMovementSummary, error) {
	relations, err := listCargoRelationsBatch(ctx, queries, []int64{cargoID})
	if err != nil {
		return nil, err
	}
	return relations.movements[cargoID], nil
}

func getLatestShippingList(ctx context.Context, queries *models.Queries, cargoID int64) (*shippinglistv1.ShippingListSummary, error) {
	row, err := queries.GetLatestCargoShippingList(ctx, cargoID)
	if err != nil {
		return nil, err
	}
	routes, err := queries.ListShippingListRoutes(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping routes: %w", err)
	}
	cargos, err := queries.ListShippingListCargoReferences(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("list shipping list cargo: %w", err)
	}

	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("shipping list %d has invalid created time: %w", row.ID, err)
	}
	protoRoutes := make([]*typesv1.ShippingRoute, 0, len(routes))
	for _, route := range routes {
		protoRoutes = append(protoRoutes, &typesv1.ShippingRoute{
			OrderNo:  route.OrderNo,
			Address:  &typesv1.AddressReference{Id: route.AddressID, FormattedAddress: route.FormattedAddress},
			Callsign: route.Callsign,
		})
	}
	protoCargos := make([]*typesv1.CargoReference, 0, len(cargos))
	for _, cargo := range cargos {
		protoCargos = append(protoCargos, &typesv1.CargoReference{Id: cargo.ID, Name: cargo.Name})
	}

	return &shippinglistv1.ShippingListSummary{
		Info: &typesv1.ShippingList{
			Id:              row.ID,
			Port:            &typesv1.LocationReference{Id: row.PortID, Name: row.PortName},
			Company:         &typesv1.CompanyReference{Id: row.CompanyID, Name: row.CompanyName},
			ShippingCompany: &typesv1.CompanyReference{Id: row.ShippingCompanyID, Name: row.ShippingCompanyName},
			Remarks:         row.Remarks,
			CreatedAt:       createdAt,
			Routes:          protoRoutes,
		},
		Cargos:        protoCargos,
		EvidenceCount: uint32(row.EvidenceCount),
	}, nil
}
