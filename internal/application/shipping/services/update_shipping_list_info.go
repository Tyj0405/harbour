package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
)

func (s *ShippingListService) UpdateShippingListInfo(ctx context.Context, tenantID int64, request *shippinglistv1.UpdateShippingListInfoRequest) (*shippinglistv1.UpdateShippingListInfoResponse, error) {
	info := request.GetInfo()
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		current, err := queries.GetShippingList(ctx, request.GetId())
		if errors.Is(err, pgx.ErrNoRows) {
			return struct{}{}, ErrShippingListNotFound
		}
		if err != nil {
			return struct{}{}, fmt.Errorf("get shipping list: %w", err)
		}
		portID := current.PortID
		if info.PortId != nil {
			portID = info.GetPortId()
		}
		companyID := current.CompanyID
		if info.CompanyId != nil {
			companyID = info.GetCompanyId()
		}
		shippingCompanyID := current.ShippingCompanyID
		if info.ShippingCompanyId != nil {
			shippingCompanyID = info.GetShippingCompanyId()
		}
		references, err := queries.ShippingListReferencesExist(ctx, &models.ShippingListReferencesExistParams{
			PortID:            portID,
			CompanyID:         companyID,
			ShippingCompanyID: shippingCompanyID,
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("check shipping list references: %w", err)
		}
		if !references.PortExists {
			return struct{}{}, ErrPortNotFound
		}
		if !references.CompanyExists {
			return struct{}{}, ErrCompanyNotFound
		}
		if !references.ShippingCompanyExists {
			return struct{}{}, ErrShippingCompanyNotFound
		}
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
			return struct{}{}, fmt.Errorf("update shipping list: %w", err)
		}
		if updatedRows == 0 {
			return struct{}{}, ErrShippingListNotFound
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.UpdateShippingListInfoResponse{}, nil
}
