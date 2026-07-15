package infrastructure

import (
	"fmt"

	"github.com/anchoranger/harbour/pkg/env"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"moul.io/zapgorm2"
)

func newPostgresDatabase(dbConfig *env.DatabaseConfig, gormConfig *gorm.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s port=%d sslmode=disable",
		dbConfig.User, dbConfig.Password, dbConfig.Name, dbConfig.Port,
	)
	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		panic(err)
	}
	return db
}

func GetDatabase(dbConfig *env.DatabaseConfig, gormConfig *gorm.Config) *gorm.DB {
	switch dbConfig.Type {
	case env.DatabaseTypePostgres:
		return newPostgresDatabase(dbConfig, gormConfig)
	default:
		panic("Unknown database type")
	}
}

func GetDatabaseWithObservability(otelZapLogger *otelzap.Logger, dbConfig *env.DatabaseConfig) *gorm.DB {
	wrappedLogger := zapgorm2.New(otelZapLogger.Logger)
	wrappedLogger.SetAsDefault()

	gormConfig := &gorm.Config{
		Logger:          wrappedLogger.LogMode(dbConfig.GormLogLevel),
		CreateBatchSize: 150,
	}
	db := GetDatabase(dbConfig, gormConfig)
	wrappedDb := InjectObservabilityToGorm(db)
	return wrappedDb
}
