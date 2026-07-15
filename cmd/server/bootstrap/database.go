package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/anchoranger/harbour/pkg/env"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"gorm.io/gorm"
)

func GetDatabase(_ context.Context, logger *otelzap.Logger, conf *env.DatabaseConfig) *gorm.DB {
	if logger == nil {
		panic("logger is nil")
	}
	if conf == nil {
		panic("database config is nil")
	}
	db := infrastructure.GetDatabaseWithObservability(logger, conf)
	return db
}
