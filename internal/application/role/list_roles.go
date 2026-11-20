package role

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *RoleHandler) ListRoles(ctx context.Context, request *rolev1.ListRolesRequest) (*rolev1.ListRolesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	var (
		currentPage = request.Pagination.Page
		totalPage   uint32
		total       int64
	)

	rows, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*RoleAndPolicies, error) {
		queries := models.New(tx)

		var err error
		total, err = queries.CountRole(ctx, models.CountRoleParams{HideSoftDeleted: true})
		if err != nil {
			return nil, err
		}

		totalPage = uint32(max(total-1, 0))/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)
		currentPage = max(currentPage, 1)

		if total == 0 {
			return []*RoleAndPolicies{}, nil
		}

		roles, err := queries.ListRoles(ctx, &models.ListRolesParams{
			Offset:          int32((currentPage - 1) * request.Pagination.PageSize),
			Limit:           int32(request.Pagination.PageSize),
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		policies, err := queries.ListRolePoliciesByIds(ctx, slicesx.Props(roles, func(v *models.ListRolesRow) int64 { return v.Role.ID }))
		if errors.Is(err, pgx.ErrNoRows) {
			policies = []*models.ListRolePoliciesByIdsRow{}
		} else if err != nil {
			return nil, err
		}
		policiesMap := slicesx.PropsMap(policies, func(v *models.ListRolePoliciesByIdsRow) int64 { return v.RolesPolicy.RoleID })

		return slicesx.Props(roles, func(v *models.ListRolesRow) *RoleAndPolicies {
			policies, ok := policiesMap[v.Role.ID]
			if !ok {
				policies = []*models.ListRolePoliciesByIdsRow{}
			}

			return &RoleAndPolicies{
				Role: &mapperpb.MapToRoleParams{
					Role:          &v.Role,
					CreatedByName: v.User.Username,
				},
				Policies: slicesx.Props(policies, func(v *models.ListRolePoliciesByIdsRow) *mapperpb.MapToRolePoliciesParams {
					return &mapperpb.MapToRolePoliciesParams{
						RolesPolicy:   &v.RolesPolicy,
						CreatedByName: v.User.Username,
					}
				}),
			}
		}), nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to list roles", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.ListRolesResponse{
		Results: slicesx.Props(rows, func(v *RoleAndPolicies) *typesv1.Role {
			return mapperpb.MapToRole(v.Role, v.Policies)
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(rows)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(total),
		},
	}, nil
}
