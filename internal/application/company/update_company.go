package company

import (
	"context"
	"slices"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	companyv1 "github.com/anchoranger/harbour/gen/harbour/company/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *CompanyHandler) UpdateCompany(ctx context.Context, request *companyv1.UpdateCompanyRequest) (*companyv1.UpdateCompanyResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_COMPANY) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	updatePaths := request.UpdateMask.Paths
	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		if err := models.New(tx).UpdateCompany(ctx, &models.UpdateCompanyParams{
			ID:               info.Id,
			Name:             models.NilableIf(info.Name, slices.Contains(updatePaths, "name")),
			RegistrationCode: models.NilableIf(info.RegistrationCode, slices.Contains(updatePaths, "registration_code")),
			Email:            models.NilableIf(info.Email, slices.Contains(updatePaths, "email")),
			PhoneNumber:      models.NilableIf(info.PhoneNumber, slices.Contains(updatePaths, "phone_number")),
		}); err != nil {
			return nil, err
		}

		if slices.Contains(updatePaths, "addresses") {
			companyAddressesIds := slicesx.Props(info.Addresses, func(v *typesv1.Address) int64 { return v.Id })

			if err := MergeCompanyAddresses(ctx, tx, info.Id, companyAddressesIds); err != nil {
				return nil, err
			}
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create company", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &companyv1.UpdateCompanyResponse{}, nil
}
