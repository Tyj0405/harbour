package port

import (
	"context"
	"slices"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/geojson"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	portv1 "github.com/anchoranger/harbour/gen/harbour/port/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *PortHandler) UpdatePort(ctx context.Context, request *portv1.UpdatePortRequest) (*portv1.UpdatePortResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	updatePaths := request.UpdateMask.Paths
	var area *geom.MultiPolygon
	if slices.Contains(updatePaths, "area") && info.Area != nil {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Area, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "area geojson is invalid.")
		}

		area, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "area geojson is not a valid multipolygon.")
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdatePort(ctx, &models.UpdatePortParams{
			ID:           info.Id,
			Name:         models.NilableIf(info.Name, slices.Contains(updatePaths, "name")),
			Callsign:     models.NilableIf(info.Callsign, slices.Contains(updatePaths, "callsign")),
			Area:         area,
			AreaDoUpdate: slices.Contains(updatePaths, "area"),
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update port", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &portv1.UpdatePortResponse{}, nil
}
