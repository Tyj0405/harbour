package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
)

func (s *TaskService) AssignTasks(ctx context.Context, tenantID, userID int64, request *taskv1.AssignTasksRequest) (*taskv1.AssignTasksResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]int64, error) {
		queries := models.New(tx)

		exists, err := queries.TaskAssigneeExists(ctx, request.GetAssignedUserId())
		if err != nil {
			return nil, fmt.Errorf("check assigned user: %w", err)
		}
		if !exists {
			return nil, ErrAssignedUserNotFound
		}

		updatedIDs, err := queries.AssignTasks(ctx, &models.AssignTasksParams{
			AssignedUserID: request.GetAssignedUserId(),
			TaskIds:        request.GetTaskId(),
		})
		if err != nil {
			return nil, fmt.Errorf("assign tasks: %w", err)
		}
		if len(updatedIDs) != len(request.GetTaskId()) {
			return nil, ErrTaskNotFound
		}

		if err := queries.CreateTaskAssignmentNotifications(ctx, &models.CreateTaskAssignmentNotificationsParams{
			ActorID: userID, RecipientID: request.GetAssignedUserId(), TaskIds: updatedIDs,
		}); err != nil {
			return nil, fmt.Errorf("notify task assignment: %w", err)
		}
		return updatedIDs, nil
	})
	if err != nil {
		return nil, err
	}
	return &taskv1.AssignTasksResponse{}, nil
}
