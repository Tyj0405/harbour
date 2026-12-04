package company

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"
	"github.com/twpayne/go-geom/encoding/geojson"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	companyv1 "github.com/anchoranger/harbour/gen/harbour/company/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *CompanyHandler) CreateCompany(ctx context.Context, request *companyv1.CreateCompanyRequest) (*companyv1.CreateCompanyResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_COMPANY) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	companyId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		companyId, err := queries.InsertCompany(ctx, &models.InsertCompanyParams{
			Name:             info.Name,
			RegistrationCode: info.RegistrationCode,
			Email:            info.Email,
			PhoneNumber:      info.PhoneNumber,
		})
		if err != nil {
			return 0, err
		}

		companyAddressesIds := make([]int64, len(info.Addresses))
		for i, address := range info.Addresses {
			var coordinate *geom.MultiPolygon
			if address.Coordinate != nil {
				var geometry geom.T
				if err := geojson.Unmarshal(address.Coordinate, &geometry); err != nil {
					return 0, connect.NewError(connect.CodeInvalidArgument, fmt.Sprintf("addresses.[%d].coordinate geojson is invalid.", i))
				}

				coordinate, ok = geometry.(*geom.MultiPolygon)
				if !ok {
					return 0, connect.NewError(connect.CodeInvalidArgument, fmt.Sprintf("addresses.[%d].coordinate geojson is not a valid multipolygon.", i))
				}
			}

			addressId, err := queries.InsertAddress(ctx, &models.InsertAddressParams{
				UnitNo:      address.UnitNo,
				Address1:    address.Address_1,
				Address2:    address.Address_2,
				Address3:    address.Address_3,
				City:        address.City,
				State:       address.State,
				Postcode:    address.Postcode,
				CountryCode: address.CountryCode,
				Coordinate:  coordinate,
			})
			if err != nil {
				return 0, err
			}

			companyAddressesIds[i] = addressId
		}

		if err := MergeCompanyAddresses(ctx, tx, companyId, companyAddressesIds); err != nil {
			return 0, err
		}

		return companyId, nil
	})
	if err, ok := errors.AsType[*connect.Error](err); ok {
		return nil, err
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create company", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &companyv1.CreateCompanyResponse{CreatedId: companyId}, nil
}
