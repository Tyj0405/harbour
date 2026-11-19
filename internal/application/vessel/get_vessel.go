package vessel

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	vesselv1 "github.com/anchoranger/harbour/gen/harbour/vessel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *VesselHandler) GetVessel(ctx context.Context, request *vesselv1.GetVesselRequest) (*vesselv1.GetVesselResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	row, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.GetVesselByIdRow, error) {
		return models.New(tx).GetVesselById(ctx, &models.GetVesselByIdParams{
			ID:              request.Id,
			ShowSoftDeleted: false,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to get vessel %d: %v", request.Id, err))
		return nil, common.ErrInternal
	}

	return &vesselv1.GetVesselResponse{Info: mapperpb.MapToVessel(&row.Vessel, &row.VesselNavigationStatus, mapperpb.MapToVesselParams{
		AnchorageName:    row.AnchorageName,
		ChannelName:      row.ChannelName,
		BerthName:        row.BerthName,
		OwnerCompanyName: row.OwnerCompanyName,
	})}, nil
}
