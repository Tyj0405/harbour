package terminal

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
	terminalv1 "github.com/anchoranger/harbour/gen/harbour/terminal/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
)

func (handler *TerminalHandler) UpdateTerminal(ctx context.Context, request *terminalv1.UpdateTerminalRequest) (*terminalv1.UpdateTerminalResponse, error) {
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
		return nil, models.New(tx).UpdateTerminal(ctx, &models.UpdateTerminalParams{
			ID:           info.Id,
			Name:         models.NilableIf(info.Name, slices.Contains(updatePaths, "name")),
			Type:         models.NilableIf(mappersql.MapToTerminalType(info.Type), slices.Contains(updatePaths, "type")),
			Area:         area,
			AreaDoUpdate: slices.Contains(updatePaths, "area"),
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update terminal", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &terminalv1.UpdateTerminalResponse{}, nil
}
