package tenanthandler

import (
	"context"
	"errors"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"

	rootmodels "github.com/anchoranger/harbour/gen/dbsqlc/root"
	v1 "github.com/anchoranger/harbour/gen/harbour/tenant/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *TenantHandler) RegisterTenant(ctx context.Context, request *v1.RegisterTenantRequest) (*v1.RegisterTenantResponse, error) {
	tenantId, err := s.pool.WithRootSchema(ctx, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := rootmodels.New(tx)

		_, err := queries.GetTenantByIdentifier(ctx, request.Tenant.Identifier)
		if err == nil {
			return 0, common.ErrConflict
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, common.ErrInternal
		}

		tenantId, err := queries.InsertTenant(ctx, &rootmodels.InsertTenantParams{
			Identifier: request.Tenant.Identifier,
			Name:       request.Tenant.Name,
		})
		if err != nil {
			return 0, common.ErrInternal
		}

		return tenantId, nil
	})
	if err != nil {
		return nil, err
	}

	if err := s.pool.CreateTenantSchema(tenantId); err != nil {
		return nil, common.ErrInternal
	}

	// cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html#argon2id
	hashedPassword, err := argon2id.CreateHash(request.RootUser.Password, &argon2id.Params{
		Memory:      12288,
		Iterations:  3,
		Parallelism: 1,
	})
	if err != nil {
		return nil, common.ErrInternal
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
			return 0, common.ErrInternal
		}

		return userId, nil
	})
	if err != nil {
		return nil, err
	}

	return &v1.RegisterTenantResponse{}, nil
}
