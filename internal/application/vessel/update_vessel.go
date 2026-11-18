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

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	vesselv1 "github.com/anchoranger/harbour/gen/harbour/vessel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
)

func (handler *VesselHandler) UpdateVessel(ctx context.Context, request *vesselv1.UpdateVesselRequest) (*vesselv1.UpdateVesselResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	var coordinate *geom.MultiPolygon
	updatePaths := request.UpdateMask.Paths
	info := request.Info
	navigation := info.GetNavigation()
	if slices.Contains(updatePaths, "navigation.geometry") {
		var geometry geom.T
		if err := geojson.Unmarshal(navigation.GetGeometry(), &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is invalid.")
		}

		coordinate, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is not a valid multipolygon.")
		}
	}
	var anchorageID, channelID, berthID *int64
	if navigation.GetAnchorage() != nil {
		anchorageID = &navigation.Anchorage.Id
	}
	if navigation.GetChannel() != nil {
		channelID = &navigation.Channel.Id
	}
	if navigation.GetBerth() != nil {
		berthID = &navigation.Berth.Id
	}
	var ownerCompanyID *int64
	if info.GetOwnerCompany() != nil {
		ownerCompanyID = &info.OwnerCompany.Id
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
			OwnerCompanyDoUpdate: slices.Contains(updatePaths, "owner_company.id"),
			OwnerCompanyID:       ownerCompanyID,
		}); err != nil {
			return nil, err
		}

		if err := queries.UpdateVesselNavigationStatus(ctx, &models.UpdateVesselNavigationStatusParams{
			VesselID:           info.Id,
			CoordinateDoUpdate: slices.Contains(updatePaths, "navigation.geometry"),
			Coordinate:         If(coordinate != nil, *coordinate, geom.MultiPolygon{}),
			Status:             If(slices.Contains(updatePaths, "navigation.status"), new(mappersql.MapToVesselNavigationStatus(navigation.Status)), nil),
			AnchorageID:        If(slices.Contains(updatePaths, "navigation.anchorage.id"), anchorageID, nil),
			ChannelID:          If(slices.Contains(updatePaths, "navigation.channel.id"), channelID, nil),
			BerthID:            If(slices.Contains(updatePaths, "navigation.berth.id"), berthID, nil),
		}); err != nil {
			return nil, err
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update vessel %d: %v", info.Id, err))
		return nil, common.ErrInternal
	}

	return &vesselv1.UpdateVesselResponse{}, nil
}
