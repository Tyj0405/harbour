package storage

import (
	"context"
	"errors"
	"slices"

	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	storagev1 "github.com/anchoranger/harbour/gen/harbour/storage/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *StorageHandler) ListStorages(ctx context.Context, request *storagev1.ListStoragesRequest) (*storagev1.ListStoragesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	var (
		currentPage = request.Pagination.Page
		totalPage   uint32
		total       int64
		wharfsMap   map[int64]*models.Wharf
	)

	storageTypes := make([]string, 0)
	for _, storageType := range request.Filter.Type {
		if t := mappersql.MapToStorageType(storageType); t != "" {
			storageTypes = append(storageTypes, t)
		}
	}

	rows, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*models.ListStoragesRow, error) {
		queries := models.New(tx)

		var err error
		total, err = queries.CountStorages(ctx, &models.CountStoragesParams{
			Query:           request.Filter.Query,
			HideSoftDeleted: true,
			WharfIds:        nil,
			StorageTypes:    models.NilableSlice(storageTypes),
		})
		if err != nil {
			return nil, err
		}

		totalPage = uint32(max(total-1, 0))/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)
		currentPage = max(currentPage, 1)

		storages, err := queries.ListStorages(ctx, &models.ListStoragesParams{
			Query:           request.Filter.Query,
			WharfIds:        nil,
			StorageTypes:    models.NilableSlice(storageTypes),
			Offset:          int32((currentPage - 1) * request.Pagination.PageSize),
			Limit:           int32(request.Pagination.PageSize),
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		if slices.Contains(request.ReadMask.Paths, "wharf") {
			wharfs, err := queries.GetWharfsByIds(ctx, slicesx.Props(storages, func(v *models.ListStoragesRow) int64 {
				return v.WharfID
			}))
			if errors.Is(err, pgx.ErrNoRows) {
				return storages, nil
			}
			if err != nil {
				return nil, err
			}

			wharfsMap = slicesx.PropMap(wharfs, func(v *models.Wharf) int64 {
				return v.ID
			})
		}

		return storages, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to list storages", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &storagev1.ListStoragesResponse{
		Results: slicesx.Props(rows, func(v *models.ListStoragesRow) *storagev1.Storage {
			storage := mapperpb.MapToStorage(v)
			if wharfsMap != nil {
				if wharf, ok := wharfsMap[v.WharfID]; ok {
					storage.Wharf = mapperpb.MapToWharf(wharf)
				}
			}
			return storage
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(rows)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(total),
		},
	}, nil
}
