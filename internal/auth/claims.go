package auth

type UserClaims struct {
	TenantId            int64
	UserId              int64
	JwtVersion          int32
	AuthenticationState AuthenticationState
}
