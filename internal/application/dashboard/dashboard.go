package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	dashboardv1 "github.com/anchoranger/harbour/gen/harbour/dashboard/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

// Stable wire component IDs for the built-in UI blocks; the database stores
// their names, not foreign keys to the legacy dashboard_components catalogue.
var componentNames = map[int64]string{
	1: "incidents", 2: "tasks", 3: "entries", 4: "vessels", 5: "cargo", 6: "notifications",
	7: "infrastructure", 8: "users", 9: "companies", 10: "recent_incidents",
	11: "vessel_attention", 12: "incident_summary", 13: "activity",
}

func encodeLayouts(layouts []*dashboardv1.DashboardLayoutInput) ([]byte, error) {
	records := make([]map[string]any, 0, len(layouts))
	for _, layout := range layouts {
		component, ok := componentNames[layout.ComponentId]
		if !ok {
			return nil, connect.NewError(connect.CodeInvalidArgument, "unknown dashboard component")
		}
		data := map[string]any{}
		if layout.Data != nil {
			data = layout.Data.AsMap()
		}
		data["position"] = layout.Position
		records = append(records, map[string]any{"component": component, "title": layout.Title, "data": data})
	}
	return json.Marshal(records)
}

func (handler *Handler) dashboardError(ctx context.Context, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return common.ErrNotFound
	}
	var rpc *connect.Error
	if errors.As(err, &rpc) {
		return err
	}
	var constraint *pgconn.PgError
	if errors.As(err, &constraint) && constraint.Code == "23503" {
		return connect.NewError(connect.CodeInvalidArgument, "a referenced dashboard resource no longer exists")
	}
	handler.logger.ErrorContext(ctx, "dashboard operation failed", zap.Error(err))
	return common.ErrInternal
}

func (handler *Handler) GetOperationalOverview(ctx context.Context, request *dashboardv1.GetOperationalOverviewRequest) (*dashboardv1.GetOperationalOverviewResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	limit := int32(6)
	if request.NumberOfRecents != nil {
		limit = int32(request.GetNumberOfRecents())
	}
	data, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) ([]byte, error) {
		return models.New(tx).GetDashboardOperationalOverview(ctx, &models.GetDashboardOperationalOverviewParams{PortID: request.PortId, RecentLimit: limit})
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	overview := &dashboardv1.OperationalOverview{}
	if err := protojson.Unmarshal(data, overview); err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.GetOperationalOverviewResponse{Overview: overview}, nil
}

func (handler *Handler) ListDashboards(ctx context.Context, request *dashboardv1.ListDashboardsRequest) (*dashboardv1.ListDashboardsResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	page, size := request.Pagination.Page, request.Pagination.PageSize
	var total int64
	rows, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*models.ListDashboardsRow, error) {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, err
		}
		q := models.New(tx)
		var err error
		total, err = q.CountDashboards(ctx, &models.CountDashboardsParams{UserID: caller.UserId, SearchQuery: request.GetQuery(), PortIds: request.PortId, CreatorIds: request.CreatedByUserId, MyPreference: request.IsMyPreference, PortDefault: request.IsPortDefault})
		if err != nil {
			return nil, err
		}
		return q.ListDashboards(ctx, &models.ListDashboardsParams{UserID: caller.UserId, SearchQuery: request.GetQuery(), PortIds: request.PortId, CreatorIds: request.CreatedByUserId, MyPreference: request.IsMyPreference, PortDefault: request.IsPortDefault, ResultLimit: int32(size), ResultOffset: int64(uint64(page-1) * uint64(size))})
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	if total > math.MaxUint32 {
		return nil, handler.dashboardError(ctx, fmt.Errorf("dashboard count exceeds pagination capacity"))
	}
	pages := max(uint32(1), uint32((uint64(total)+uint64(size)-1)/uint64(size)))
	response := &dashboardv1.ListDashboardsResponse{Pagination: &typesv1.PaginationResponse{CurrentPage: page, TotalPage: pages, TotalCount: uint32(total), NumberOfResults: uint32(len(rows))}}
	for _, row := range rows {
		response.Details = append(response.Details, &dashboardv1.DashboardSummary{Info: &typesv1.Dashboard{Id: row.ID, Name: row.Name, Port: &typesv1.LocationReference{Id: row.PortID, Name: row.PortName}, CreatedBy: &typesv1.UserReference{Id: row.CreatedBy, Username: row.CreatorName}}, IsMyPreference: row.IsMyPreference, IsPortDefault: row.IsPortDefault})
	}
	return response, nil
}

func (handler *Handler) GetDashboard(ctx context.Context, request *dashboardv1.GetDashboardRequest) (*dashboardv1.GetDashboardResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	details, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (*dashboardv1.DashboardDetails, error) {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, err
		}
		q := models.New(tx)
		row, err := q.GetDashboard(ctx, &models.GetDashboardParams{ID: request.Id, UserID: caller.UserId})
		if err != nil {
			return nil, err
		}
		result := &dashboardv1.DashboardDetails{Dashboard: &typesv1.Dashboard{Id: row.ID, Name: row.Name, Port: &typesv1.LocationReference{Id: row.PortID, Name: row.PortName}, CreatedBy: &typesv1.UserReference{Id: row.CreatedBy, Username: row.CreatorName}}, IsMyPreference: row.IsMyPreference, IsPortDefault: row.IsPortDefault}
		layouts, err := q.ListDashboardLayouts(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		for _, layout := range layouts {
			data := &structpb.Struct{}
			if err := protojson.Unmarshal(layout.Data, data); err != nil {
				return nil, err
			}
			position := data.Fields["position"].GetNumberValue()
			if position < 0 || position > math.MaxUint32 || position != math.Trunc(position) {
				return nil, fmt.Errorf("invalid saved layout position")
			}
			result.Layouts = append(result.Layouts, &typesv1.DashboardLayout{Id: layout.ID, Component: layout.Component, Title: layout.Title, Position: uint32(position), Data: data})
		}
		return result, nil
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.GetDashboardResponse{Details: details}, nil
}

func (handler *Handler) CreateDashboard(ctx context.Context, request *dashboardv1.CreateDashboardRequest) (*dashboardv1.CreateDashboardResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	layouts, err := encodeLayouts(request.Info.Layouts)
	if err != nil {
		return nil, err
	}
	id, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		q := models.New(tx)
		// Serialize per-user preferences; creating a private layout selects it atomically.
		if _, err := q.LockDashboardPreferenceUser(ctx, caller.UserId); err != nil {
			return 0, err
		}
		row, err := q.CreateDashboard(ctx, &models.CreateDashboardParams{Name: request.Info.Name, PortID: request.Info.PortId, CreatedBy: caller.UserId})
		if err != nil {
			return 0, err
		}
		if err := q.InsertDashboardLayouts(ctx, &models.InsertDashboardLayoutsParams{DashboardID: row.ID, Layouts: layouts}); err != nil {
			return 0, err
		}
		if err := q.ClearMyDashboardPreference(ctx, &models.ClearMyDashboardPreferenceParams{UserID: caller.UserId, PortID: row.PortID}); err != nil {
			return 0, err
		}
		if err := q.AddMyDashboardPreference(ctx, &models.AddMyDashboardPreferenceParams{UserID: caller.UserId, DashboardID: row.ID}); err != nil {
			return 0, err
		}
		return row.ID, nil
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.CreateDashboardResponse{CreatedId: id}, nil
}

func (handler *Handler) UpdateDashboard(ctx context.Context, request *dashboardv1.UpdateDashboardRequest) (*dashboardv1.UpdateDashboardResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	layouts, err := encodeLayouts(request.Info.Layouts)
	if err != nil {
		return nil, err
	}
	_, err = handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		q := models.New(tx)
		if request.Info.PortId != nil {
			current, err := q.GetDashboard(ctx, &models.GetDashboardParams{ID: request.Id, UserID: caller.UserId})
			if err != nil {
				return nil, err
			}
			if current.PortID != request.Info.GetPortId() {
				return nil, connect.NewError(connect.CodeInvalidArgument, "create a new dashboard to use a different port")
			}
		}
		// Ownership is part of UPDATE, and its row lock serializes complete replacements.
		_, err := q.UpdateDashboard(ctx, &models.UpdateDashboardParams{ID: request.Id, UserID: caller.UserId, Name: request.Info.Name, PortID: request.Info.PortId})
		if err != nil {
			return nil, err
		}
		if err := q.RemoveDashboardLayouts(ctx, request.Id); err != nil {
			return nil, err
		}
		return nil, q.InsertDashboardLayouts(ctx, &models.InsertDashboardLayoutsParams{DashboardID: request.Id, Layouts: layouts})
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.UpdateDashboardResponse{}, nil
}

func (handler *Handler) SetMyDashboardPreference(ctx context.Context, request *dashboardv1.SetMyDashboardPreferenceRequest) (*dashboardv1.SetMyDashboardPreferenceResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	_, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		q := models.New(tx)
		if _, err := q.LockDashboardPreferenceUser(ctx, caller.UserId); err != nil {
			return nil, err
		}
		row, err := q.GetDashboard(ctx, &models.GetDashboardParams{ID: request.Id, UserID: caller.UserId})
		if err != nil {
			return nil, err
		}
		if !request.State {
			return nil, q.RemoveMyDashboardPreference(ctx, &models.RemoveMyDashboardPreferenceParams{UserID: caller.UserId, DashboardID: row.ID})
		}
		if err := q.ClearMyDashboardPreference(ctx, &models.ClearMyDashboardPreferenceParams{UserID: caller.UserId, PortID: row.PortID}); err != nil {
			return nil, err
		}
		return nil, q.AddMyDashboardPreference(ctx, &models.AddMyDashboardPreferenceParams{UserID: caller.UserId, DashboardID: row.ID})
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.SetMyDashboardPreferenceResponse{}, nil
}

func (handler *Handler) SetPortDefaultDashboardPreference(ctx context.Context, request *dashboardv1.SetPortDefaultDashboardPreferenceRequest) (*dashboardv1.SetPortDefaultDashboardPreferenceResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !caller.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_ADMIN) {
		return nil, common.ErrUnauthorized
	}
	_, err := handler.pool.WithTenantSchema(ctx, caller.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		q := models.New(tx)
		row, err := q.GetDashboard(ctx, &models.GetDashboardParams{ID: request.Id, UserID: caller.UserId})
		if err != nil {
			return nil, err
		}
		if _, err := q.LockDashboardPreferencePort(ctx, row.PortID); err != nil {
			return nil, err
		}
		if !request.State {
			return nil, q.RemovePortDashboardPreference(ctx, &models.RemovePortDashboardPreferenceParams{PortID: row.PortID, DashboardID: row.ID})
		}
		if err := q.ClearPortDashboardPreference(ctx, row.PortID); err != nil {
			return nil, err
		}
		return nil, q.AddPortDashboardPreference(ctx, &models.AddPortDashboardPreferenceParams{PortID: row.PortID, DashboardID: row.ID})
	})
	if err != nil {
		return nil, handler.dashboardError(ctx, err)
	}
	return &dashboardv1.SetPortDefaultDashboardPreferenceResponse{}, nil
}
