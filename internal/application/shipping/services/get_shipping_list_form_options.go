package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ShippingListService) GetShippingListFormOptions(ctx context.Context, tenantID int64) (*shippinglistv1.GetShippingListFormOptionsResponse, error) {
	return s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*shippinglistv1.GetShippingListFormOptionsResponse, error) {
		queries := models.New(tx)
		companies, err := queries.ListShippingCompanyOptions(ctx)
		if err != nil {
			return nil, fmt.Errorf("list shipping company options: %w", err)
		}
		addresses, err := queries.ListShippingAddressOptions(ctx)
		if err != nil {
			return nil, fmt.Errorf("list shipping address options: %w", err)
		}
		response := &shippinglistv1.GetShippingListFormOptionsResponse{
			Companies: make([]*typesv1.CompanyReference, 0, len(companies)),
			Addresses: make([]*typesv1.AddressReference, 0, len(addresses)),
		}
		for _, company := range companies {
			response.Companies = append(response.Companies, &typesv1.CompanyReference{
				Id:   company.ID,
				Name: company.Name,
			})
		}
		for _, address := range addresses {
			response.Addresses = append(response.Addresses, &typesv1.AddressReference{
				Id:               address.ID,
				FormattedAddress: address.FormattedAddress,
			})
		}
		return response, nil
	})
}
