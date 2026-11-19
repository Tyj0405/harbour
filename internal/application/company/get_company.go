package company

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	companyv1 "github.com/anchoranger/harbour/gen/harbour/company/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

type companyAndAddresses struct {
	company   *models.Company
	addresses []*models.Address
}

func (handler *CompanyHandler) GetCompany(ctx context.Context, request *companyv1.GetCompanyRequest) (*companyv1.GetCompanyResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	result, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*companyAndAddresses, error) {
		queries := models.New(tx)

		company, err := queries.GetCompanyById(ctx, models.GetCompanyByIdParams{
			ID:              request.Id,
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		companyAddresses, err := queries.GetCompanyAddressesByIds(ctx, []int64{company.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			return &companyAndAddresses{company, []*models.Address{}}, nil
		}
		if err != nil {
			return nil, err
		}

		return &companyAndAddresses{company, slicesx.Props(companyAddresses, func(v *models.GetCompanyAddressesByIdsRow) *models.Address {
			return &v.Address
		})}, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get company", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &companyv1.GetCompanyResponse{Info: mapperpb.MapToCompany(result.company, result.addresses)}, nil
}
