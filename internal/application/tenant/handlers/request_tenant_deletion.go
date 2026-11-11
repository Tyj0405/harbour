package tenanthandler

import (
	"context"
	"fmt"

	v1 "github.com/anchoranger/harbour/gen/harbour/tenant/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *TenantHandler) RequestTenantDeletion(ctx context.Context, request *v1.RequestTenantDeletionRequest) (*v1.RequestTenantDeletionResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}
	userClaims, _ := claims.FromContext(ctx)

	// TODO: Check user perms

	_, err := s.pool.Exec(ctx, fmt.Sprintf("ALTER SCHEMA t%[1]d TO d%[1]d", userClaims.TenantId))
	if err != nil {
		return nil, common.ErrInternal
	}

	return &v1.RequestTenantDeletionResponse{}, nil
}
