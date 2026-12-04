package terminal

import (
	"context"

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

func (handler *TerminalHandler) CreateTerminal(ctx context.Context, request *terminalv1.CreateTerminalRequest) (*terminalv1.CreateTerminalResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	var area *geom.MultiPolygon
	if info.Area != nil {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Area, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "area geojson is invalid.")
		}

		area, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "area geojson is not a valid multipolygon.")
		}
	}

	terminalId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		return models.New(tx).InsertTerminal(ctx, &models.InsertTerminalParams{
			Name:   info.Name,
			Type:   mappersql.MapToTerminalType(info.Type),
			Area:   area,
			PortID: info.PortId,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create terminal", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &terminalv1.CreateTerminalResponse{CreatedId: terminalId}, nil
}
