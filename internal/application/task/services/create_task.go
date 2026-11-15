package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	notificationservices "github.com/anchoranger/harbour/internal/application/notification/services"
)

func (s *TaskService) CreateTask(ctx context.Context, tenantID, userID int64, request *taskv1.CreateTaskRequest) (*taskv1.CreateTaskResponse, error) {
	info := request.GetInfo()

	var startAt *time.Time
	if info.GetStartAt() != nil {
		value := info.GetStartAt().AsTime()
		startAt = &value
	}
	endAt := info.GetEndAt().AsTime()

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		references, err := queries.TaskReferencesExist(ctx, &models.TaskReferencesExistParams{
			AssignedUserID: info.GetAssignedUserId(),
			PortID:         info.GetPortId(),
		})
		if err != nil {
			return 0, fmt.Errorf("check task references: %w", err)
		}
		if !references.AssignedUserExists {
			return 0, ErrAssignedUserNotFound
		}
		if !references.PortExists {
			return 0, ErrPortNotFound
		}

		taskID, err := queries.CreateTask(ctx, &models.CreateTaskParams{
			AssignedUserID: info.GetAssignedUserId(),
			PortID:         info.GetPortId(),
			Name:           info.GetName(),
			Description:    info.GetDescription(),
			StartAt:        startAt,
			EndAt:          endAt,
			CreatedBy:      userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create task: %w", err)
		}

		_, err = queries.CreateTaskLog(ctx, &models.CreateTaskLogParams{
			TaskID:      taskID,
			Status:      models.TaskStatusPending,
			Description: info.GetDescription(),
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create initial task log: %w", err)
		}

		if err := notificationservices.CreateAutomaticNotification(
			ctx,
			queries,
			userID,
			"New task assigned: "+info.GetName(),
			fmt.Sprintf("Task TSK-%d has been assigned to you.", taskID),
			info.GetAssignedUserId(),
		); err != nil {
			return 0, err
		}

		return taskID, nil
	})
	if err != nil {
		return nil, err
	}
	return &taskv1.CreateTaskResponse{CreatedId: createdID}, nil
}
