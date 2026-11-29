package repository

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

type Repository struct {
	logger *otelzap.Logger
	db     models.DBTX
}

func (repo *Repository) Queries() *models.Queries {
	return models.New(repo.db)
}

func New(logger *otelzap.Logger, db models.DBTX) *Repository {
	return &Repository{logger, db}
}
