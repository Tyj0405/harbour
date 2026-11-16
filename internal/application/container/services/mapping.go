package services

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func containerFromValues(id int64, cin string, sizeID int64, width, length, height int32) *typesv1.CargoContainer {
	return &typesv1.CargoContainer{
		Id:  id,
		Cin: cin,
		Size: &typesv1.ContainerStandardizedSize{
			Id:       sizeID,
			WidthFt:  width,
			LengthFt: length,
			HeightFt: height,
		},
	}
}

func containerFromListRow(row *models.ListContainersRow) *typesv1.CargoContainer {
	return containerFromValues(row.ID, row.Cin, row.SizeID, row.WidthFt, row.LengthFt, row.HeightFt)
}

func containerFromGetRow(row *models.GetContainerRow) *typesv1.CargoContainer {
	return containerFromValues(row.ID, row.Cin, row.SizeID, row.WidthFt, row.LengthFt, row.HeightFt)
}

func hasDuplicateIDs(ids []int64) bool {
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}
