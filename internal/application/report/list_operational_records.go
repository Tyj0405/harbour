package report

import (
	"context"
	"fmt"
	"math"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	reportv1 "github.com/anchoranger/harbour/gen/harbour/report/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) ListOperationalRecords(ctx context.Context, request *reportv1.ListOperationalRecordsRequest) (*reportv1.ListOperationalRecordsResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	response, err := h.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (*reportv1.ListOperationalRecordsResponse, error) {
		// Count, page and cargo references must describe the same database snapshot.
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, err
		}
		return listOperationalRecords(ctx, models.New(tx), request)
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "list operational records", zap.Error(err))
		return nil, common.ErrInternal
	}
	return response, nil
}

func listOperationalRecords(ctx context.Context, q *models.Queries, request *reportv1.ListOperationalRecordsRequest) (*reportv1.ListOperationalRecordsResponse, error) {
	types := make([]int32, 0, len(request.RecordType))
	for _, value := range request.RecordType {
		types = append(types, int32(value))
	}
	total, err := q.CountOperationalRecords(ctx, &models.CountOperationalRecordsParams{RangeStart: request.RangeStart.AsTime(), RangeEnd: request.RangeEnd.AsTime(), RecordTypes: types})
	if err != nil {
		return nil, fmt.Errorf("count report records: %w", err)
	}
	if total > math.MaxUint32 {
		return nil, fmt.Errorf("report record count exceeds pagination capacity")
	}
	pageSize := request.Pagination.PageSize
	totalPages := max(uint32((uint64(total)+uint64(pageSize)-1)/uint64(pageSize)), 1)
	page := min(request.Pagination.Page, totalPages)
	response := &reportv1.ListOperationalRecordsResponse{
		Pagination:  &typesv1.PaginationResponse{CurrentPage: page, TotalPage: totalPages, TotalCount: uint32(total)},
		GeneratedAt: timestamppb.Now(),
	}
	if total == 0 {
		return response, nil
	}
	rows, err := q.ListOperationalRecords(ctx, &models.ListOperationalRecordsParams{
		RangeStart: request.RangeStart.AsTime(), RangeEnd: request.RangeEnd.AsTime(), RecordTypes: types,
		ResultLimit: int32(pageSize), ResultOffset: int64(uint64(page-1) * uint64(pageSize)),
	})
	if err != nil {
		return nil, fmt.Errorf("list report records: %w", err)
	}
	ids := &models.ListReportMovementCargosParams{OnloadingIds: []int64{}, UnloadingIds: []int64{}}
	for _, row := range rows {
		switch row.MovementType {
		case 1:
			ids.OnloadingIds = append(ids.OnloadingIds, row.ID)
		case 2:
			ids.UnloadingIds = append(ids.UnloadingIds, row.ID)
		}
	}
	cargos := make(map[movementKey][]*typesv1.CargoReference)
	if len(ids.OnloadingIds)+len(ids.UnloadingIds) > 0 {
		items, err := q.ListReportMovementCargos(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf("list report movement cargos: %w", err)
		}
		for _, item := range items {
			key := movementKey{item.MovementType, item.MovementID}
			cargos[key] = append(cargos[key], &typesv1.CargoReference{Id: item.CargoID, Name: item.CargoName})
		}
	}
	for _, row := range rows {
		record, err := recordFromRow(row, cargos)
		if err != nil {
			return nil, err
		}
		response.Results = append(response.Results, record)
	}
	response.Pagination.NumberOfResults = uint32(len(response.Results))
	return response, nil
}
