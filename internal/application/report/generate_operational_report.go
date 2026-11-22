package report

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	reportv1 "github.com/anchoranger/harbour/gen/harbour/report/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (h *Handler) GenerateOperationalReport(ctx context.Context, request *reportv1.GenerateOperationalReportRequest) (*reportv1.GenerateOperationalReportResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	row, err := h.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.GenerateOperationalReportRow, error) {
		return models.New(tx).GenerateOperationalReport(ctx, &models.GenerateOperationalReportParams{RangeStart: request.RangeStart.AsTime(), RangeEnd: request.RangeEnd.AsTime()})
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "generate operational report", zap.Error(err))
		return nil, common.ErrInternal
	}
	return &reportv1.GenerateOperationalReportResponse{Report: &reportv1.OperationalReport{
		RangeStart: request.RangeStart, RangeEnd: request.RangeEnd, GeneratedAt: timestamppb.Now(),
		CargoCount: uint64(row.CargoCount), TaskCount: uint64(row.TaskCount), IncidentCount: uint64(row.IncidentCount), MovementCount: uint64(row.MovementCount),
		TaskStatusCounts: []*reportv1.ReportTaskStatusCount{
			{Status: typesv1.TaskStatus_TASK_STATUS_PENDING, Count: uint64(row.PendingCount)},
			{Status: typesv1.TaskStatus_TASK_STATUS_ONGOING, Count: uint64(row.OngoingCount)},
			{Status: typesv1.TaskStatus_TASK_STATUS_COMPLETED, Count: uint64(row.CompletedCount)},
			{Status: typesv1.TaskStatus_TASK_STATUS_INCOMPLETE, Count: uint64(row.IncompleteCount)},
		},
		IncidentStatusCounts: []*reportv1.ReportIncidentStatusCount{
			{Status: typesv1.IncidentStatus_INCIDENT_STATUS_OPEN, Count: uint64(row.OpenCount)},
			{Status: typesv1.IncidentStatus_INCIDENT_STATUS_INVESTIGATING, Count: uint64(row.InvestigatingCount)},
			{Status: typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVING, Count: uint64(row.ResolvingCount)},
			{Status: typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVED, Count: uint64(row.ResolvedCount)},
			{Status: typesv1.IncidentStatus_INCIDENT_STATUS_NOT_PLANNED, Count: uint64(row.NotPlannedCount)},
		},
		MovementTypeCounts: []*reportv1.ReportMovementTypeCount{
			{MovementType: typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING, Count: uint64(row.OnloadingCount)},
			{MovementType: typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING, Count: uint64(row.UnloadingCount)},
		},
	}}, nil
}
