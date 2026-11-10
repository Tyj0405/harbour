package common

import "connectrpc.com/connect/v2"

var (
	ErrUnauthenticated = connect.NewError(connect.CodeUnauthenticated, "not authenticated")
	ErrUnauthorized    = connect.NewError(connect.CodePermissionDenied, "not enough permission")
	ErrInternal        = connect.NewError(connect.CodeInternal, "something went wrong")
)
