package vessel

import (
	"context"
	"fmt"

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

func (handler *VesselHandler) CreateVessel(ctx context.Context, request *vesselv1.CreateVesselRequest) (*vesselv1.CreateVesselResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_VESSEL) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info

	var coordinate *geom.MultiPolygon
	if info.Navigation != nil && info.Navigation.Coordinate != nil {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Navigation.Coordinate, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is invalid.")
		}

		coordinate, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "navigation.coordinate geojson is not a valid multipolygon.")
		}
	}

	vesselId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		vesselId, err := queries.InsertVessel(ctx, &models.InsertVesselParams{
			Name:           info.Name,
			Type:           mappersql.MapToVesselType(info.Type),
			Imo:            info.Imo,
			Mmsi:           info.Mmsi,
			Callsign:       info.Callsign,
			Dwt:            info.Dwt,
			OwnerCompanyID: IfFunc(info.OwnerCompany != nil, func() *int64 { return &info.OwnerCompany.Id }, mapper.NilFunc),
		})
		if err != nil {
			return 0, err
		}

		if info.Navigation != nil {
			if err := queries.InsertVesselNavigationStatus(ctx, &models.InsertVesselNavigationStatusParams{
				VesselID:    vesselId,
				Coordinate:  coordinate,
				Status:      mappersql.MapToVesselNavigationStatus(info.Navigation.Status),
				AnchorageID: IfFunc(info.Navigation.Anchorage != nil, func() *int64 { return &info.Navigation.Anchorage.Id }, mapper.NilFunc),
				ChannelID:   IfFunc(info.Navigation.Channel != nil, func() *int64 { return &info.Navigation.Channel.Id }, mapper.NilFunc),
				BerthID:     IfFunc(info.Navigation.Berth != nil, func() *int64 { return &info.Navigation.Berth.Id }, mapper.NilFunc),
			}); err != nil {
				return 0, err
			}
		} else {
			if err := queries.InsertVesselNavigationStatus(ctx, &models.InsertVesselNavigationStatusParams{
				VesselID:    vesselId,
				Coordinate:  coordinate,
				Status:      models.NavigationStatusUnderway,
				AnchorageID: nil,
				ChannelID:   nil,
				BerthID:     nil,
			}); err != nil {
				return 0, err
			}
		}

		return vesselId, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to create vessel: %v", err))
		return nil, common.ErrInternal
	}

	return &vesselv1.CreateVesselResponse{CreatedId: vesselId}, nil
}
