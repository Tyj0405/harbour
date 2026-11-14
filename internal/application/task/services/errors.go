package services

import "errors"

var (
	ErrInvalidStatus        = errors.New("invalid task status")
	ErrTaskNotFound         = errors.New("task not found")
	ErrAssignedUserNotFound = errors.New("assigned user does not exist")
	ErrPortNotFound         = errors.New("port does not exist")
	ErrInvalidCalendarRange = errors.New("calendar range_start must be before range_end")
)
