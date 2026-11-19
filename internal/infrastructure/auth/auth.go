package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	authmodel "github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type AuthManager struct {
	pool       *database.Pool
	redis      *redis.Client
	jwtManager *JwtManager
}

func NewAuthManager(pool *database.Pool, redis *redis.Client, jwtManager *JwtManager) *AuthManager {
	return &AuthManager{pool, redis, jwtManager}
}

func getJwtTokenFromContext(ctx context.Context) (string, bool) {
	info, ok := connect.CallInfoForServerContext(ctx)
	if !ok {
		return "", false
	}

	accessToken := info.RequestHeader().Get("Authorization")
	accessToken = strings.TrimPrefix(accessToken, "Bearer ")
	if accessToken == "" {
		return "", false
	}

	return accessToken, true
}

func (manager *AuthManager) invalidate(ctx context.Context, tokenString Token) error {
	jwtClaims, err := manager.jwtManager.Verify(tokenString)
	if err != nil {
		return err
	}

	manager.redis.Set(ctx, "blacklist_"+tokenString.GetToken(), "", time.Until(jwtClaims.ExpiresAt.Time))
	return nil
}

func (manager *AuthManager) Verify(ctx context.Context) (*authmodel.UserClaims, error) {
	accessToken, ok := getJwtTokenFromContext(ctx)
	if !ok {
		return nil, errors.New("access token not specified")
	}

	count, _ := manager.redis.Exists(ctx, "blacklist_"+accessToken).Result()
	if count > 0 {
		return nil, errors.New("blacklisted token")
	}

	jwtClaims, err := manager.jwtManager.Verify(AccessToken(accessToken))
	if err != nil {
		return nil, fmt.Errorf("invalid access token: %v", err)
	}

	return &jwtClaims.User, nil
}

func (manager *AuthManager) VerifyWithDatabase(ctx context.Context) (*authmodel.UserAuthenticationContext, error) {
	userClaims, err := manager.Verify(ctx)
	if err != nil {
		return nil, err
	}

	user, err := manager.pool.WithTenantSchema(ctx, userClaims.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.GetUserRoleAndPoliciesRow, error) {
		return models.New(tx).GetUserRoleAndPolicies(ctx, models.GetUserRoleAndPoliciesParams{
			ID:              userClaims.UserId,
			HideSoftDeleted: true,
		})
	})
	if err != nil {
		_ = manager.Logout(ctx, nil)
		return nil, fmt.Errorf("stale claims context: %v", err)
	}

	if user.JwtVersion != userClaims.JwtVersion {
		_ = manager.Logout(ctx, nil)
		return nil, fmt.Errorf("stale claims version %d to %d (actual)", userClaims.JwtVersion, user.JwtVersion)
	}

	userPolicies, err := authmodel.FromUserAndClaims(userClaims, user)
	if err != nil {
		return nil, err
	}
	return userPolicies, nil
}

func (manager *AuthManager) Impersonate(ctx context.Context, userContext *authmodel.UserAuthenticationContext, targetId int64) (*authmodel.UserAuthenticationContext, error) {
	if userContext.IsAuthenticated(authmodel.AuthenticationStateRefresh) {
		return nil, fmt.Errorf("no authenticated enough to impersonate user")
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_IMPERSONATE_OTHER_USER) {
		return nil, fmt.Errorf("no permission to impersonate user")
	}

	user, err := manager.pool.WithTenantSchema(ctx, targetId, func(ctx context.Context, tx pgx.Tx) (*models.GetUserRoleAndPoliciesRow, error) {
		return models.New(tx).GetUserRoleAndPolicies(ctx, models.GetUserRoleAndPoliciesParams{
			ID:              targetId,
			HideSoftDeleted: true,
		})
	})
	if err != nil {
		return nil, err
	}

	impersonateContext, err := authmodel.FromUserAndClaims(&authmodel.UserClaims{
		TenantId:            userContext.TenantId,
		UserId:              targetId,
		JwtVersion:          0,
		AuthenticationState: authmodel.AuthenticationStateImpersonate,
	}, user)
	if err != nil {
		return nil, err
	}

	impersonateContext.Original = userContext
	return impersonateContext, nil
}

func (manager *AuthManager) Generate(ctx context.Context, claims authmodel.UserClaims) (AccessToken, RefreshToken, error) {
	access, refresh, err := manager.jwtManager.Generate(claims)
	if err != nil {
		return "", "", err
	}

	_ = manager.Logout(ctx, nil)
	return access, refresh, nil
}

func (manager *AuthManager) Refresh(ctx context.Context, refreshToken string) (AccessToken, RefreshToken, error) {
	jwtClaims, err := manager.jwtManager.Verify(RefreshToken(refreshToken))
	if err != nil {
		return "", "", err
	}

	userClaims := jwtClaims.User
	userClaims.AuthenticationState = authmodel.AuthenticationStateRefresh

	access, refresh, err := manager.jwtManager.Generate(userClaims)
	if err != nil {
		return "", "", err
	}

	_ = manager.Logout(ctx, &refreshToken)
	return access, refresh, nil
}

func (manager *AuthManager) Logout(ctx context.Context, refreshToken *string) error {
	accessToken, ok := getJwtTokenFromContext(ctx)
	if !ok {
		return nil
	}

	if refreshToken != nil {
		_ = manager.invalidate(ctx, RefreshToken(*refreshToken))
	}

	return manager.invalidate(ctx, AccessToken(accessToken))
}
