package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/icza/gox/slicesx"
	"github.com/twpayne/go-geom/encoding/geojson"

	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToCompany(company *models.Company, addresses []*models.Address) *typesv1.Company {
	return &typesv1.Company{
		Id:               company.ID,
		Name:             company.Name,
		RegistrationCode: company.RegistrationCode,
		Email:            company.Email,
		PhoneNumber:      company.PhoneNumber,
		Addresses: slicesx.Props(addresses, func(v *models.Address) *typesv1.Address {
			return &typesv1.Address{
				Id:          v.ID,
				UnitNo:      v.UnitNo,
				Address_1:   v.Address1,
				Address_2:   v.Address2,
				Address_3:   v.Address3,
				City:        v.City,
				State:       v.State,
				Postcode:    v.Postcode,
				CountryCode: v.CountryCode,
				Coordinate: IfFunc(v.Coordinate != nil, func() []byte {
					return First(geojson.Marshal(v.Coordinate))
				}, mapper.NilFunc),
			}
		}),
	}
}
