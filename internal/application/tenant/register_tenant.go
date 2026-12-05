package tenant

import (
	"context"
	"errors"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/application/user"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"

	rootmodels "github.com/anchoranger/harbour/gen/dbsqlc/root"
	v1 "github.com/anchoranger/harbour/gen/harbour/tenant/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *TenantHandler) RegisterTenant(ctx context.Context, request *v1.RegisterTenantRequest) (*v1.RegisterTenantResponse, error) {
	_, err := s.pool.WithRootSchema(ctx, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := rootmodels.New(tx)

		_, err := queries.GetTenantByIdentifier(ctx, request.Tenant.Identifier)
		if err == nil {
			return 0, common.ErrConflict
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			s.logger.DebugContext(ctx, "failed to find tenant existence", zap.Error(err), zap.Any("request", request))
			return 0, common.ErrInternal
		}

		tenantId, err := queries.InsertTenant(ctx, &rootmodels.InsertTenantParams{
			Identifier: request.Tenant.Identifier,
			Name:       request.Tenant.Name,
		})
		if err != nil {
			s.logger.DebugContext(ctx, "failed to insert tenant", zap.Error(err), zap.Any("request", request))
			return 0, common.ErrInternal
		}

		// https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html#argon2id
		hashedPassword, err := argon2id.CreateHash(request.RootUser.Password, argon2id.DefaultParams)
		if err != nil {
			s.logger.DebugContext(ctx, "failed to hash password", zap.Error(err), zap.Any("request", request))
			return 0, common.ErrInternal
		}

		if err := s.pool.CreateTenantSchema(tenantId); err != nil {
			s.logger.DebugContext(ctx, "failed to create tenant schema", zap.Error(err), zap.Any("request", request))
			return 0, common.ErrInternal
		}

		_, err = s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
			queries := models.New(tx)

			userId, err := queries.InsertUser(ctx, &models.InsertUserParams{
				Username:       request.RootUser.Username,
				Email:          &request.RootUser.Email,
				DisplayName:    nil,
				PhoneNumber:    nil,
				HashedPassword: &hashedPassword,
			})
			if err != nil {
				s.logger.DebugContext(ctx, "failed to insert initial user", zap.Error(err), zap.Any("request", request))
				return 0, common.ErrInternal
			}

			err = user.MergeUserRoles(ctx, tx, userId, []int64{1}) // assumed admin role is 1
			if err != nil {
				s.logger.DebugContext(ctx, "failed to add admin to user", zap.Error(err), zap.Any("request", request))
				return 0, common.ErrInternal
			}

			return userId, nil
		})
		if err != nil {
			return 0, err
		}

		return tenantId, nil
	})
	if err != nil {
		return nil, err
	}

	return &v1.RegisterTenantResponse{}, nil
}
