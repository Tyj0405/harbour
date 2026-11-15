package services

import "errors"

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrRecipientNotFound    = errors.New("one or more recipients do not exist")
	ErrDuplicateRecipient   = errors.New("the same recipient was provided more than once")
	ErrAlreadyDispatched    = errors.New("notification has already been dispatched to one or more recipients")
)
