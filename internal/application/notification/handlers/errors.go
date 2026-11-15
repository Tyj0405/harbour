package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/notification/services"
)

func notificationServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrNotificationNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrRecipientNotFound),
		errors.Is(err, services.ErrDuplicateRecipient):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	case errors.Is(err, services.ErrAlreadyDispatched):
		return connect.NewError(connect.CodeAlreadyExists, err.Error())
	default:
		return common.ErrInternal
	}
}
