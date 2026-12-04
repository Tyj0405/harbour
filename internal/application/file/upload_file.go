package file

import (
	"context"
	"errors"
	"io"
	"uuid"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"

	filev1 "github.com/anchoranger/harbour/gen/harbour/file/v1"
	"github.com/anchoranger/harbour/gen/harbour/file/v1/filev1connect"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (f *FileHandler) UploadFile(ctx context.Context, stream filev1connect.FileServiceUploadFileServerStream) error {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_UPLOAD_FILE) {
		return common.ErrUnauthorized
	}

	req, err := stream.Receive()
	if err != nil {
		return common.ErrInternal
	}

	switch req.Request.(type) {
	case *filev1.UploadFileRequest_Info:
		fileId, err := f.service.UploadFile(ctx, userContext.TenantId, userContext.UserId, req.GetInfo(), func() (content []byte, err error) {
			req, err := stream.Receive()
			if err != nil {
				return nil, err
			}
			return req.GetContent(), nil
		}, func(uploadedKB uint64) error {
			return stream.Send(&filev1.UploadFileResponse{Response: &filev1.UploadFileResponse_UploadedKb{UploadedKb: uploadedKB}})
		})
		if err != nil {
			return common.ErrInternal
		}

		err = stream.Send(&filev1.UploadFileResponse{Response: &filev1.UploadFileResponse_CreatedId{CreatedId: fileId}})
		if err != nil {
			return common.ErrInternal
		}
		return nil
	default:
		return connect.NewError(connect.CodeInvalidArgument, "first payload should be the image header")
	}
}

type UploadReader func() (content []byte, err error)

type ProgressWriter func(uploadedKB uint64) error

type ProgressReader struct {
	read  UploadReader
	write ProgressWriter

	buffer        []byte
	UploadedBytes int
}

func (reader *ProgressReader) Read(b []byte) (n int, err error) {
	if len(reader.buffer) < len(b) {
		content, err := reader.read()
		if errors.Is(err, io.EOF) && len(reader.buffer) == 0 {
			return 0, err
		} else if err != nil {
			return 0, err
		}

		if !errors.Is(err, io.EOF) {
			reader.buffer = append(reader.buffer, content...)
		}
	}

	err = reader.UploadProgress()
	if err != nil {
		return 0, err
	}

	transferredBytes := copy(b, reader.buffer)
	reader.buffer = reader.buffer[transferredBytes:]
	reader.UploadedBytes += transferredBytes

	return transferredBytes, nil
}

func (reader *ProgressReader) UploadProgress() error {
	return reader.write(uint64(reader.UploadedBytes) / 1024)
}

func (f *FileService) UploadFile(ctx context.Context, tenantId, userId int64, info *filev1.UploadFileInfo, reader UploadReader, writer ProgressWriter) (int64, error) {
	progress := &ProgressReader{
		read:   reader,
		write:  writer,
		buffer: []byte{},
	}

	url, err := f.filestore.Save(ctx, uuid.New().String(), progress)
	if err != nil {
		return 0, err
	}

	return f.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		return queries.InsertFile(ctx, &models.InsertFileParams{
			Filename:   info.Filename,
			Url:        url,
			SizeKb:     int32(progress.UploadedBytes) / 1024,
			Mimetype:   info.Mimetype,
			UploaderID: userId,
		})
	})
}
