package common

import "connectrpc.com/connect/v2"

func NewUnauthenticatedError() error {
	return connect.NewError(connect.CodeUnauthenticated, "not authenticated")
}

func NewUnauthorizedError() error {
	return connect.NewError(connect.CodePermissionDenied, "not enough permission")
}

func NewInternalError() error {
	return connect.NewError(connect.CodeInternal, "something went wrong")
}
