package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) UpdateShippingListInfo(ctx context.Context, tenantID int64, request *shippinglistv1.UpdateShippingListInfoRequest) (*shippinglistv1.UpdateShippingListInfoResponse, error) {
	info := request.GetInfo()
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		updatedRows, err := queries.UpdateShippingListInfo(ctx, &models.UpdateShippingListInfoParams{
			UpdatePort:            info.PortId != nil,
			PortID:                info.GetPortId(),
			UpdateCompany:         info.CompanyId != nil,
			CompanyID:             info.GetCompanyId(),
			UpdateShippingCompany: info.ShippingCompanyId != nil,
			ShippingCompanyID:     info.GetShippingCompanyId(),
			UpdateRemarks:         info.Remarks != nil,
			Remarks:               info.Remarks,
			ShippingLabelID:       request.GetId(),
		})
		if err != nil {
			return nil, fmt.Errorf("update shipping list: %w", shippingConstraintError(err))
		}
		if updatedRows == 0 {
			return nil, ErrShippingListNotFound
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.UpdateShippingListInfoResponse{}, nil
}
