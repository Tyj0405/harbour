package address

import (
	"context"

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

func (handler *AddressHandler) CreateAddress(ctx context.Context, request *addressv1.CreateAddressRequest) (*addressv1.CreateAddressResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_ADDRESS) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	var coordinate *geom.MultiPolygon
	if info.Coordinate != nil {
		var geometry geom.T
		if err := geojson.Unmarshal(info.Coordinate, &geometry); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, "coordinate geojson is invalid.")
		}

		coordinate, ok = geometry.(*geom.MultiPolygon)
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "coordinate geojson is not a valid multipolygon.")
		}
	}

	addressId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		return models.New(tx).InsertAddress(ctx, &models.InsertAddressParams{
			UnitNo:      info.UnitNo,
			Address1:    info.Address_1,
			Address2:    info.Address_2,
			Address3:    info.Address_3,
			City:        info.City,
			State:       info.State,
			Postcode:    info.Postcode,
			CountryCode: info.CountryCode,
			Coordinate:  coordinate,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create address", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &addressv1.CreateAddressResponse{CreatedId: addressId}, nil
}
