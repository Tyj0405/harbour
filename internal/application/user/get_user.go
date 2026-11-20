package user

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	"github.com/anchoranger/harbour/internal/application/role"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	userCtx "github.com/anchoranger/harbour/internal/ctx/user"
)

type userDetails struct {
	user            *models.User
	roles           []*role.RoleAndPolicies
	twoFactorNeeded bool
}

func (handler *UserHandler) GetUser(ctx context.Context, request *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	userContext, ok := userCtx.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	details, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*userDetails, error) {
		queries := models.New(tx)

		user, err := queries.GetUserById(ctx, models.GetUserByIdParams{
			ID:              request.Id,
			HideSoftDeleted: true,
		})
		if err != nil {
			return nil, err
		}

		userRoles, err := queries.ListUserRolesByIds(ctx, []int64{user.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			userRoles = []*models.UserRole{}
		} else if err != nil {
			return nil, err
		}

		var roles []*models.ListRolesByIdsRow
		if len(userRoles) > 0 {
			roles, err = queries.ListRolesByIds(ctx, models.ListRolesByIdsParams{
				RoleIds:         slicesx.Props(userRoles, func(v *models.UserRole) int64 { return v.RoleID }),
				HideSoftDeleted: true,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				roles = []*models.ListRolesByIdsRow{}
			} else if err != nil {
				return nil, err
			}
		} else {
			roles = []*models.ListRolesByIdsRow{}
		}

		var policies []*models.ListRolePoliciesByIdsRow
		if len(roles) > 0 {
			policies, err = queries.ListRolePoliciesByIds(ctx, slicesx.Props(roles, func(v *models.ListRolesByIdsRow) int64 { return v.Role.ID }))
			if errors.Is(err, pgx.ErrNoRows) {
				policies = []*models.ListRolePoliciesByIdsRow{}
			} else if err != nil {
				return nil, err
			}
		} else {
			policies = []*models.ListRolePoliciesByIdsRow{}
		}
		policiesMap := slicesx.PropsMap(policies, func(v *models.ListRolePoliciesByIdsRow) int64 { return v.RolesPolicy.RoleID })

		twoFactors, err := queries.GetUserTwoFactorAuthenticationMethods(ctx, user.ID)
		if err != nil {
			return nil, err
		}

		return &userDetails{
			user: user,
			roles: slicesx.Props(roles, func(v *models.ListRolesByIdsRow) *role.RoleAndPolicies {
				policies, ok := policiesMap[v.Role.ID]
				if !ok {
					policies = []*models.ListRolePoliciesByIdsRow{}
				}

				return &role.RoleAndPolicies{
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
			}),
			twoFactorNeeded: twoFactors.EmailCode+twoFactors.SmsCode+twoFactors.AuthenticatorApp > 0,
		}, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get user", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.GetUserResponse{Info: &userv1.UserDetails{
		User:            mapperpb.MapToUser(details.user),
		Roles:           slicesx.Props(details.roles, func(v *role.RoleAndPolicies) *typesv1.Role { return mapperpb.MapToRole(v.Role, v.Policies) }),
		TwoFactorNeeded: details.twoFactorNeeded,
	}}, nil
}
