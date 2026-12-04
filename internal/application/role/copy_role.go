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
)

func (handler *RoleHandler) CopyRole(ctx context.Context, request *rolev1.CopyRoleRequest) (*rolev1.CopyRoleResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_ROLE) {
		return nil, common.ErrUnauthorized
	}

	roleId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		role, err := queries.GetRoleById(ctx, models.GetRoleByIdParams{
			ID:              request.Id,
			HideSoftDeleted: true,
		})
		if err != nil {
			return 0, err
		}

		policies, err := queries.ListRolePoliciesByIds(ctx, []int64{role.Role.ID})
		if err != nil {
			return 0, err
		}

		roleId, err := queries.InsertRole(ctx, &models.InsertRoleParams{
			Name:      role.Role.Name,
			Remarks:   role.Role.Remarks,
			CreatedBy: userContext.UserId,
		})
		if err != nil {
			return 0, err
		}

		if err := MergeRolePolicies(ctx, tx, roleId, userContext.UserId, slicesx.Props(policies, func(v *models.ListRolePoliciesByIdsRow) *MergeRolePoliciesArguments {
			return &MergeRolePoliciesArguments{
				Resource: v.RolesPolicy.Resource,
				Action:   v.RolesPolicy.Action,
			}
		})); err != nil {
			return 0, err
		}

		return roleId, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to copy role", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.CopyRoleResponse{CreatedId: roleId}, nil
}
