package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/infrastructure/migration"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"gorm.io/gorm"
)

func RunMigration(_ context.Context, logger *otelzap.Logger, db *gorm.DB) {
	if logger == nil {
		panic("logger is nil")
	}
	if db == nil {
		panic("db is nil")
	}

	err := migration.AutoMigrate(db)
	if err != nil {
		panic(err)
	}
}
