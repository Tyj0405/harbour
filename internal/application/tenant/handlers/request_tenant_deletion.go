package tenanthandler

import (
	"context"
	"fmt"

	v1 "github.com/anchoranger/harbour/gen/harbour/tenant/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *TenantHandler) RequestTenantDeletion(ctx context.Context, _ *v1.RequestTenantDeletionRequest) (*v1.RequestTenantDeletionResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_TENANT) {
		return nil, common.ErrUnauthorized
	}

	_, err := s.pool.Exec(ctx, fmt.Sprintf("ALTER SCHEMA t%[1]d TO d%[1]d", userContext.TenantId))
	if err != nil {
		return nil, common.ErrInternal
	}

	return &v1.RequestTenantDeletionResponse{}, nil
}
