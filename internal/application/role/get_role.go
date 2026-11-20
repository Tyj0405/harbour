package role

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

type RoleAndPolicies struct {
	Role     *mapperpb.MapToRoleParams
	Policies []*mapperpb.MapToRolePoliciesParams
}

func (handler *RoleHandler) GetRole(ctx context.Context, request *rolev1.GetRoleRequest) (*rolev1.GetRoleResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	details, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*RoleAndPolicies, error) {
		queries := models.New(tx)

		role, err := queries.GetRoleById(ctx, models.GetRoleByIdParams{
			ID:              request.Id,
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		policies, err := queries.ListRolePoliciesByIds(ctx, []int64{role.Role.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			policies = []*models.ListRolePoliciesByIdsRow{}
		} else if err != nil {
			return nil, err
		}

		return &RoleAndPolicies{
			Role: &mapperpb.MapToRoleParams{
				Role:          &role.Role,
				CreatedByName: role.User.Username,
			},
			Policies: slicesx.Props(policies, func(v *models.ListRolePoliciesByIdsRow) *mapperpb.MapToRolePoliciesParams {
				return &mapperpb.MapToRolePoliciesParams{
					RolesPolicy:   &v.RolesPolicy,
					CreatedByName: v.User.Username,
				}
			}),
		}, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get role", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.GetRoleResponse{Info: mapperpb.MapToRole(details.Role, details.Policies)}, nil
}
