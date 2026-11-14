package auth

type ResourcePolicy string

const (
	CreateUser ResourcePolicy = "CREATE_USER"

	DeleteTenant ResourcePolicy = "DELETE_TENANT"
	// TODO: add more
)
