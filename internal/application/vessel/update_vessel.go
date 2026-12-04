package vessel

import (
	"context"
	"fmt"
	"slices"

	"connectrpc.com/connect/v2"
	. "github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/geojson"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	vesselv1 "github.com/anchoranger/harbour/gen/harbour/vessel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
)

func (handler *VesselHandler) UpdateVessel(ctx context.Context, request *vesselv1.UpdateVesselRequest) (*vesselv1.UpdateVesselResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_VESSEL) {
		return nil, common.ErrUnauthorized
	}

	var coordinate *geom.MultiPolygon
	updatePaths := request.UpdateMask.Paths
	info := request.Info
	if info.Navigation != nil && slices.Contains(updatePaths, "navigation.coordinate") {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Navigation.Coordinate, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is invalid.")
		}

		coordinate, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is not a valid multipolygon.")
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)

		if err := queries.UpdateVessel(ctx, &models.UpdateVesselParams{
			ID:                   info.Id,
			Name:                 If(slices.Contains(updatePaths, "name"), &info.Name, nil),
			Type:                 If(slices.Contains(updatePaths, "type"), new(mappersql.MapToVesselType(info.Type)), nil),
			ImoDoUpdate:          slices.Contains(updatePaths, "imo"),
			Imo:                  info.Imo,
			MmsiDoUpdate:         slices.Contains(updatePaths, "mmsi"),
			Mmsi:                 info.Mmsi,
			CallsignDoUpdate:     slices.Contains(updatePaths, "callsign"),
			Callsign:             info.Callsign,
			Dwt:                  If(slices.Contains(updatePaths, "dwt"), &info.Dwt, nil),
			OwnerCompanyDoUpdate: slices.Contains(updatePaths, "owner_company.id") && info.OwnerCompany != nil,
			OwnerCompanyID:       IfFunc(info.OwnerCompany != nil, func() *int64 { return &info.OwnerCompany.Id }, mapper.NilFunc),
		}); err != nil {
			return nil, err
		}

		if info.Navigation != nil {
			if err := queries.UpdateVesselNavigationStatus(ctx, &models.UpdateVesselNavigationStatusParams{
				VesselID:           info.Id,
				CoordinateDoUpdate: slices.Contains(updatePaths, "navigation.coordinate"),
				Coordinate:         coordinate,
				Status:             If(slices.Contains(updatePaths, "navigation.status"), new(mappersql.MapToVesselNavigationStatus(info.Navigation.Status)), nil),
				AnchorageID: IfFunc(slices.Contains(updatePaths, "navigation.anchorage.id") && info.Navigation.Anchorage != nil, func() *int64 {
					return &info.Navigation.Anchorage.Id
				}, mapper.NilFunc),
				ChannelID: IfFunc(slices.Contains(updatePaths, "navigation.channel.id") && info.Navigation.Channel != nil, func() *int64 {
					return &info.Navigation.Channel.Id
				}, mapper.NilFunc),
				BerthID: IfFunc(slices.Contains(updatePaths, "navigation.berth.id") && info.Navigation.Berth != nil, func() *int64 {
					return &info.Navigation.Berth.Id
				}, mapper.NilFunc),
			}); err != nil {
				return nil, err
			}
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update vessel %d: %v", info.Id, err))
		return nil, common.ErrInternal
	}

	return &vesselv1.UpdateVesselResponse{}, nil
}
