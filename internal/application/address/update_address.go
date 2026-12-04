package address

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

	addressv1 "github.com/anchoranger/harbour/gen/harbour/address/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AddressHandler) UpdateAddress(ctx context.Context, request *addressv1.UpdateAddressRequest) (*addressv1.UpdateAddressResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_UPDATE_ADDRESS) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	updatePaths := request.UpdateMask.Paths
	var coordinate *geom.MultiPolygon
	if info.Coordinate != nil && slices.Contains(updatePaths, "coordinate") {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Coordinate, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "coordinate geojson is invalid.")
		}

		coordinate, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "coordinate geojson is not a valid multipolygon.")
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdateAddress(ctx, &models.UpdateAddressParams{
			ID:                 info.Id,
			UnitNo:             models.NilableIf(info.UnitNo, slices.Contains(updatePaths, "unit_no")),
			Address1:           models.NilableIf(info.Address_1, slices.Contains(updatePaths, "address_1")),
			Address2DoUpdate:   slices.Contains(updatePaths, "address_2"),
			Address2:           info.Address_2,
			Address3DoUpdate:   slices.Contains(updatePaths, "address_3"),
			Address3:           info.Address_3,
			City:               models.NilableIf(info.City, slices.Contains(updatePaths, "city")),
			State:              models.NilableIf(info.State, slices.Contains(updatePaths, "state")),
			Postcode:           models.NilableIf(info.Postcode, slices.Contains(updatePaths, "postcode")),
			CountryCode:        models.NilableIf(info.CountryCode, slices.Contains(updatePaths, "country_code")),
			CoordinateDoUpdate: slices.Contains(updatePaths, "coordinate"),
			Coordinate:         coordinate,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update address", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &addressv1.UpdateAddressResponse{}, nil
}
