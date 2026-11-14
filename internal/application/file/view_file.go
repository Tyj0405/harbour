package file

import (
	"context"
	"errors"
	"io"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	filev1 "github.com/anchoranger/harbour/gen/harbour/file/v1"
	"github.com/anchoranger/harbour/gen/harbour/file/v1/filev1connect"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (f *FileHandler) ViewFile(ctx context.Context, request *filev1.ViewFileRequest, stream filev1connect.FileServiceViewFileServerStream) error {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return common.ErrUnauthenticated
	}

	reader, err := f.service.GetFileContent(ctx, userContext.TenantId, request.FileId)
	if errors.Is(err, ErrNotFound) {
		return common.ErrNotFound
	}
	if err != nil {
		return common.ErrInternal
	}

	buffer := make([]byte, min(request.ChunkSizeKb*1024, 1*1024*1024)) // server defined 1MB max buffer to prevent DoS
	for {
		n, err := reader.Read(buffer)
		if err != nil && err != io.EOF {
			return common.ErrInternal
		}

		if n == 0 {
			return nil
		}

		err = stream.Send(&filev1.ViewFileResponse{Content: buffer[:n]})
		if err != nil {
			return common.ErrInternal
		}
	}
}

func (f *FileService) GetFileContent(ctx context.Context, tenantId, fileID int64) (io.Reader, error) {
	file, err := f.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.File, error) {
		queries := models.New(tx)

		return queries.GetFileById(ctx, fileID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return f.filestore.Get(ctx, file.Url)
}

var (
	ErrNotFound = errors.New("file is not found")
)
