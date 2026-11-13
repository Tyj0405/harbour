package services

import (
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func taskFromListRow(row *models.ListTasksRow) (*typesv1.Task, error) {
	endAt := timestamppb.New(row.EndAt)
	if err := endAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid end time: %w", row.ID, err)
	}
	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid created time: %w", row.ID, err)
	}

	task := &typesv1.Task{
		Id: row.ID,
		AssignedUser: &typesv1.UserReference{
			Id:       row.AssignedUserID,
			Username: row.AssignedUserUsername,
		},
		Port: &typesv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		Name:        row.Name,
		Description: row.Description,
		EndAt:       endAt,
		CreatedBy: &typesv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}
	if row.StartAt != nil {
		startAt := timestamppb.New(*row.StartAt)
		if err := startAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("task %d has an invalid start time: %w", row.ID, err)
		}
		task.StartAt = startAt
	}
	return task, nil
}

func taskFromSummaryRow(row *models.GetTaskSummaryRow) (*typesv1.Task, error) {
	endAt := timestamppb.New(row.EndAt)
	if err := endAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid end time: %w", row.ID, err)
	}
	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid created time: %w", row.ID, err)
	}

	task := &typesv1.Task{
		Id: row.ID,
		AssignedUser: &typesv1.UserReference{
			Id:       row.AssignedUserID,
			Username: row.AssignedUserUsername,
		},
		Port: &typesv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		Name:        row.Name,
		Description: row.Description,
		EndAt:       endAt,
		CreatedBy: &typesv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}
	if row.StartAt != nil {
		startAt := timestamppb.New(*row.StartAt)
		if err := startAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("task %d has an invalid start time: %w", row.ID, err)
		}
		task.StartAt = startAt
	}
	return task, nil
}

func taskFromCalendarRow(row *models.ListTaskCalendarRow) (*typesv1.Task, error) {
	endAt := timestamppb.New(row.EndAt)
	if err := endAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid end time: %w", row.ID, err)
	}
	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("task %d has an invalid created time: %w", row.ID, err)
	}

	task := &typesv1.Task{
		Id: row.ID,
		AssignedUser: &typesv1.UserReference{
			Id:       row.AssignedUserID,
			Username: row.AssignedUserUsername,
		},
		Port: &typesv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		Name:        row.Name,
		Description: row.Description,
		EndAt:       endAt,
		CreatedBy: &typesv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}
	if row.StartAt != nil {
		startAt := timestamppb.New(*row.StartAt)
		if err := startAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("task %d has an invalid start time: %w", row.ID, err)
		}
		task.StartAt = startAt
	}
	return task, nil
}

func taskStatusToDatabase(status typesv1.TaskStatus) (models.TaskStatus, error) {
	switch status {
	case typesv1.TaskStatus_TASK_STATUS_PENDING:
		return models.TaskStatusPending, nil
	case typesv1.TaskStatus_TASK_STATUS_ONGOING:
		return models.TaskStatusOngoing, nil
	case typesv1.TaskStatus_TASK_STATUS_COMPLETED:
		return models.TaskStatusCompleted, nil
	case typesv1.TaskStatus_TASK_STATUS_INCOMPLETE:
		return models.TaskStatusIncomplete, nil
	default:
		return "", ErrInvalidStatus
	}
}

func taskStatusFromDatabase(status models.TaskStatus) (typesv1.TaskStatus, error) {
	switch status {
	case models.TaskStatusPending:
		return typesv1.TaskStatus_TASK_STATUS_PENDING, nil
	case models.TaskStatusOngoing:
		return typesv1.TaskStatus_TASK_STATUS_ONGOING, nil
	case models.TaskStatusCompleted:
		return typesv1.TaskStatus_TASK_STATUS_COMPLETED, nil
	case models.TaskStatusIncomplete:
		return typesv1.TaskStatus_TASK_STATUS_INCOMPLETE, nil
	default:
		return typesv1.TaskStatus_TASK_STATUS_UNSPECIFIED,
			fmt.Errorf("unknown database task status %q", status)
	}
}
