package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *TaskService) GetTask(ctx context.Context, tenantID int64, request *taskv1.GetTaskRequest) (*taskv1.GetTaskResponse, error) {
	var logs []*models.ListTaskLogsRow

	task, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*models.GetTaskSummaryRow, error) {
		queries := models.New(tx)

		task, err := queries.GetTaskSummary(ctx, request.GetTaskId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get task summary: %w", err)
		}

		logs, err = queries.ListTaskLogs(ctx, request.GetTaskId())
		if err != nil {
			return nil, fmt.Errorf("list task logs: %w", err)
		}

		return task, nil
	})
	if err != nil {
		return nil, err
	}

	info, err := taskFromSummaryRow(task)
	if err != nil {
		return nil, err
	}

	taskLogs := make([]*typesv1.TaskLog, 0, len(logs))
	for _, row := range logs {
		status, err := taskStatusFromDatabase(row.Status)
		if err != nil {
			return nil, err
		}
		createdAt := timestamppb.New(row.CreatedAt)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("task log %d has an invalid created time: %w", row.ID, err)
		}

		taskLogs = append(taskLogs, &typesv1.TaskLog{
			Id:          row.ID,
			Status:      status,
			Description: row.Description,
			Remarks:     row.Remarks,
			CreatedAt:   createdAt,
			CreatedBy: &typesv1.UserReference{
				Id:       row.CreatedBy,
				Username: row.CreatedByUsername,
			},
		})
	}

	return &taskv1.GetTaskResponse{
		Details: &taskv1.TaskDetails{Info: info, Logs: taskLogs},
	}, nil
}
