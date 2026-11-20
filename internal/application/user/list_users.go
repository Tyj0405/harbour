package user

import (
	"context"
	"errors"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/application/role"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *UserHandler) ListUsers(ctx context.Context, request *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	var (
		currentPage = request.Pagination.Page
		totalPage   uint32
		total       int64
	)

	details, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*userDetails, error) {
		queries := models.New(tx)

		var err error
		total, err = queries.CountUser(ctx, models.CountUserParams{HideSoftDeleted: true})
		if err != nil {
			return nil, err
		}

		totalPage = uint32(max(total-1, 0))/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)
		currentPage = max(currentPage, 1)

		if total == 0 {
			return []*userDetails{}, nil
		}

		users, err := queries.ListUsers(ctx, &models.ListUsersParams{
			Query:           request.Query,
			RoleIds:         request.RoleIds,
			Offset:          int32((currentPage - 1) * request.Pagination.PageSize),
			Limit:           int32(request.Pagination.PageSize),
			HideSoftDeleted: true,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			users = []*models.User{}
		} else if err != nil {
			return nil, err
		}

		var userRoles []*models.UserRole
		if len(users) > 0 {
			userRoles, err = queries.ListUserRolesByIds(ctx, slicesx.Props(users, func(v *models.User) int64 { return v.ID }))
			if errors.Is(err, pgx.ErrNoRows) {
				userRoles = []*models.UserRole{}
			} else if err != nil {
				return nil, err
			}
		} else {
			userRoles = []*models.UserRole{}
		}
		userRolesMap := slicesx.PropsMap(userRoles, func(v *models.UserRole) int64 { return v.UserID })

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
		rolesMap := slicesx.PropMap(roles, func(v *models.ListRolesByIdsRow) int64 { return v.Role.ID })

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

		var twoFactors []*models.ListUser2FAMethodsRow
		if len(users) > 0 {
			twoFactors, err = queries.ListUser2FAMethods(ctx, models.ListUser2FAMethodsParams{
				UserIds:         slicesx.Props(users, func(v *models.User) int64 { return v.ID }),
				HideSoftDeleted: false,
			})
			if err != nil {
				return nil, err
			}
		} else {
			twoFactors = []*models.ListUser2FAMethodsRow{}
		}
		twoFactorsMap := slicesx.PropMap(twoFactors, func(v *models.ListUser2FAMethodsRow) int64 { return v.ID })

		return slicesx.Props(users, func(v *models.User) *userDetails {
			userRoles, ok := userRolesMap[v.ID]
			if !ok {
				userRoles = []*models.UserRole{}
			}
			roles := slicesx.Props(userRoles, func(v *models.UserRole) *models.ListRolesByIdsRow {
				return rolesMap[v.RoleID]
			})
			twoFactors := twoFactorsMap[v.ID]

			return &userDetails{
				user: v,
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
			}
		}), nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to list user", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.ListUsersResponse{
		Results: slicesx.Props(details, func(v *userDetails) *userv1.UserSummary {
			return &userv1.UserSummary{
				User:            mapperpb.MapToUser(v.user),
				Roles:           slicesx.Props(v.roles, func(v *role.RoleAndPolicies) *typesv1.Role { return mapperpb.MapToRole(v.Role, v.Policies) }),
				TwoFactorNeeded: v.twoFactorNeeded,
			}
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(details)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(total),
		},
	}, nil
}
