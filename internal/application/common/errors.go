package common

import "connectrpc.com/connect/v2"

var (
	ErrUnauthenticated        = connect.NewError(connect.CodeUnauthenticated, "not authenticated")
	ErrNeedFullAuthentication = connect.NewError(connect.CodeUnauthenticated, "need full authentication")
	ErrUnauthorized           = connect.NewError(connect.CodePermissionDenied, "not enough permission")
	ErrInternal               = connect.NewError(connect.CodeInternal, "something went wrong")
	ErrConflict               = connect.NewError(connect.CodeAlreadyExists, "record already exists")
	ErrNotFound               = connect.NewError(connect.CodeNotFound, "resource is not found")
)
