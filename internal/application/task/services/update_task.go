package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
)

func (s *TaskService) UpdateTask(ctx context.Context, tenantID, userID int64, request *taskv1.UpdateTaskRequest) (*taskv1.UpdateTaskResponse, error) {
	info := request.GetInfo()

	var startAt *time.Time
	updateStartAt := info.GetStartAtUpdate() != nil
	if value := info.GetStartAt(); value != nil {
		converted := value.AsTime()
		startAt = &converted
	}

	var endAt time.Time
	if info.GetEndAt() != nil {
		endAt = info.GetEndAt().AsTime()
	}

	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)

		if info.AssignedUserId != nil {
			exists, err := queries.TaskAssigneeExists(ctx, info.GetAssignedUserId())
			if err != nil {
				return nil, fmt.Errorf("check assigned user: %w", err)
			}
			if !exists {
				return nil, ErrAssignedUserNotFound
			}
		}
		if info.PortId != nil {
			exists, err := queries.TaskPortExists(ctx, info.GetPortId())
			if err != nil {
				return nil, fmt.Errorf("check task port: %w", err)
			}
			if !exists {
				return nil, ErrPortNotFound
			}
		}

		_, err := queries.UpdateTask(ctx, &models.UpdateTaskParams{
			UpdateAssignedUser: info.AssignedUserId != nil,
			AssignedUserID:     info.GetAssignedUserId(),
			UpdatePort:         info.PortId != nil,
			PortID:             info.GetPortId(),
			UpdateName:         info.Name != nil,
			Name:               info.GetName(),
			UpdateDescription:  info.Description != nil,
			Description:        info.GetDescription(),
			UpdateStartAt:      updateStartAt,
			StartAt:            startAt,
			UpdateEndAt:        info.GetEndAt() != nil,
			EndAt:              endAt,
			TaskID:             request.GetTaskId(),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("update task: %w", err)
		}

		task, err := queries.GetTaskById(ctx, request.GetTaskId())
		if err != nil {
			return nil, err
		}

		if info.AssignedUserId != nil {
			err = s.notificationDispatch.Create(
				ctx,
				queries,
				userID,
				fmt.Sprintf("Task assigned: TSK-%d", request.TaskId),
				fmt.Sprintf("Task TSK-%d details have been reassigned to you.", request.TaskId),
				info.GetAssignedUserId(),
			)
		} else {
			err = s.notificationDispatch.Create(
				ctx,
				queries,
				userID,
				fmt.Sprintf("Task updated: TSK-%d", request.TaskId),
				fmt.Sprintf("Task TSK-%d details have been updated.", request.TaskId),
				task.CreatedBy,
			)
		}

		return nil, err
	})
	if err != nil {
		return nil, err
	}
	return &taskv1.UpdateTaskResponse{}, nil
}
