package auth

type AuthenticationState uint8

const (
	AuthenticationStateTwoFactor AuthenticationState = iota
	AuthenticationStateRefresh
	AuthenticationStateFull
)

type UserClaims struct {
	TenantId            int64
	UserId              int64
	JwtVersion          int32
	AuthenticationState AuthenticationState
}
