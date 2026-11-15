package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
)

func (s *TaskService) AppendTaskLog(ctx context.Context, tenantID, userID int64, request *taskv1.AppendTaskLogRequest) (*taskv1.AppendTaskLogResponse, error) {
	info := request.GetInfo()
	databaseStatus, err := taskStatusToDatabase(info.GetStatus())
	if err != nil {
		return nil, err
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		if _, err := queries.GetTaskSummary(ctx, request.GetTaskId()); errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrTaskNotFound
		} else if err != nil {
			return 0, fmt.Errorf("get task before appending log: %w", err)
		}

		logID, err := queries.CreateTaskLog(ctx, &models.CreateTaskLogParams{
			TaskID:      request.GetTaskId(),
			Status:      databaseStatus,
			Description: info.GetDescription(),
			Remarks:     info.Remarks,
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("append task log: %w", err)
		}

		return logID, nil
	})
	if err != nil {
		return nil, err
	}
	return &taskv1.AppendTaskLogResponse{CreatedId: createdID}, nil
}
