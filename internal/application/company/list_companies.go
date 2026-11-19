package company

import (
	"context"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	companyv1 "github.com/anchoranger/harbour/gen/harbour/company/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *CompanyHandler) ListCompanies(ctx context.Context, request *companyv1.ListCompaniesRequest) (*companyv1.ListCompaniesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	var (
		currentPage = request.Pagination.Page
		totalPage   uint32
		total       int64
	)

	rows, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*companyAndAddresses, error) {
		queries := models.New(tx)

		var err error
		total, err = queries.CountCompanies(ctx, models.CountCompaniesParams{
			Query:           request.Query,
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		totalPage = uint32(max(total-1, 0))/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)
		currentPage = max(currentPage, 1)

		if total == 0 {
			return []*companyAndAddresses{}, nil
		}

		companies, err := queries.ListCompanies(ctx, &models.ListCompaniesParams{
			Query:           request.Query,
			HideSoftDeleted: true,
			Offset:          int32((currentPage - 1) * request.Pagination.PageSize),
			Limit:           int32(request.Pagination.PageSize),
		})
		if err != nil {
			return nil, err
		}

		companyAddresses, err := queries.GetCompanyAddressesByIds(ctx, slicesx.Props(companies, func(v *models.Company) int64 { return v.ID }))
		if err != nil {
			return nil, err
		}
		companyAddressesMap := slicesx.PropsMap(companyAddresses, func(v *models.GetCompanyAddressesByIdsRow) int64 { return v.CompanyID })

		return slicesx.Props(companies, func(v *models.Company) *companyAndAddresses {
			addresses, ok := companyAddressesMap[v.ID]
			if !ok {
				return &companyAndAddresses{v, []*models.Address{}}
			}

			return &companyAndAddresses{v, slicesx.Props(addresses, func(v *models.GetCompanyAddressesByIdsRow) *models.Address { return &v.Address })}
		}), nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to list companies", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &companyv1.ListCompaniesResponse{
		Results: slicesx.Props(rows, func(v *companyAndAddresses) *typesv1.Company {
			return mapperpb.MapToCompany(v.company, v.addresses)
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(rows)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(total),
		},
	}, nil
}
