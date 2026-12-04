package wharf

import (
	"context"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/geojson"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	wharfv1 "github.com/anchoranger/harbour/gen/harbour/wharf/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *WharfHandler) CreateWharf(ctx context.Context, request *wharfv1.CreateWharfRequest) (*wharfv1.CreateWharfResponse, error) {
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

	wharfId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		return models.New(tx).InsertWharf(ctx, &models.InsertWharfParams{
			Name:           info.Name,
			Identification: info.Identification,
			Area:           area,
			TerminalID:     info.TerminalId,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create wharf", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &wharfv1.CreateWharfResponse{CreatedId: wharfId}, nil
}
