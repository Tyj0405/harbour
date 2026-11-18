package vessel

import (
	"context"
	"fmt"

	. "github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	vesselv1 "github.com/anchoranger/harbour/gen/harbour/vessel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
)

func (handler *VesselHandler) CreateVessel(ctx context.Context, request *vesselv1.CreateVesselRequest) (*vesselv1.CreateVesselResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	info := request.Info
	navigation := info.GetNavigation()
	var anchorageID, channelID, berthID *int64
	if navigation.GetAnchorage() != nil {
		anchorageID = &navigation.Anchorage.Id
	} else if navigation.GetChannel() != nil {
		channelID = &navigation.Channel.Id
	} else if navigation.GetBerth() != nil {
		berthID = &navigation.Berth.Id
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
			OwnerCompanyID: If(info.OwnerCompany != nil, &info.OwnerCompany.Id, nil),
		})
		if err != nil {
			return 0, err
		}

		if err := queries.InsertVesselNavigationStatus(ctx, &models.InsertVesselNavigationStatusParams{
			VesselID:    vesselId,
			Coordinate:  geom.MultiPolygon{},
			Status:      mappersql.MapToVesselNavigationStatus(navigation.Status),
			AnchorageID: anchorageID,
			ChannelID:   channelID,
			BerthID:     berthID,
		}); err != nil {
			return 0, err
		}

		return vesselId, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to create vessel: %v", err))
		return nil, common.ErrInternal
	}

	return &vesselv1.CreateVesselResponse{CreatedId: vesselId}, nil
}
