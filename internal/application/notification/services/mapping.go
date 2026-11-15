package services

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func notificationFromValues(
	id int64,
	title string,
	content string,
	createdBy int64,
	createdByUsername string,
	createdAt time.Time,
) (*typesv1.Notification, error) {
	createdAtTimestamp := timestamppb.New(createdAt)
	if err := createdAtTimestamp.CheckValid(); err != nil {
		return nil, fmt.Errorf("notification %d has an invalid created time: %w", id, err)
	}

	return &typesv1.Notification{
		Id:      id,
		Title:   title,
		Content: content,
		CreatedBy: &typesv1.UserReference{
			Id:       createdBy,
			Username: createdByUsername,
		},
		CreatedAt: createdAtTimestamp,
	}, nil
}

func optionalTimestamp(value *time.Time) (*timestamppb.Timestamp, error) {
	if value == nil {
		return nil, nil
	}

	timestamp := timestamppb.New(*value)
	if err := timestamp.CheckValid(); err != nil {
		return nil, err
	}
	return timestamp, nil
}

func recipientIDs(recipients []*notificationv1.NotificationRecipient) ([]int64, error) {
	ids := make([]int64, 0, len(recipients))
	seen := make(map[int64]struct{}, len(recipients))
	for _, recipient := range recipients {
		id := recipient.GetUserId()
		if _, exists := seen[id]; exists {
			return nil, ErrDuplicateRecipient
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}
