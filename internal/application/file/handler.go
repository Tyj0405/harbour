package file

import (
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/anchoranger/harbour/internal/infrastructure/file"
)

type FileHandler struct {
	logger  *otelzap.Logger
	service *FileService
}

type FileService struct {
	pool      *database.Pool
	filestore file.FileStore
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger, store file.FileStore) *FileHandler {
	return &FileHandler{logger, &FileService{pool, store}}
}
