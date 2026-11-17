package common

import (
	"context"
	"errors"
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

var (
	ErrDuplicateFile = errors.New("the same attachment file was provided more than once")
	ErrFileNotFound  = errors.New("attachment file does not exist")
)

func AttachmentFileIDs(images []*typesv1.ImageEvidenceAttachment) ([]int64, error) {
	ids := make([]int64, 0, len(images))
	seen := make(map[int64]struct{}, len(images))
	for _, image := range images {
		id := image.GetFileId()
		if _, duplicate := seen[id]; duplicate {
			return nil, ErrDuplicateFile
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func ValidateFiles(ctx context.Context, queries *models.Queries, images []*typesv1.ImageEvidenceAttachment) error {
	fileIDs, err := AttachmentFileIDs(images)
	if err != nil {
		return err
	}
	return ValidateFileIDs(ctx, queries, fileIDs)
}

func ValidateFileIDs(ctx context.Context, queries *models.Queries, fileIDs []int64) error {
	if len(fileIDs) == 0 {
		return nil
	}
	exist, err := queries.AllFilesExist(ctx, fileIDs)
	if err != nil {
		return fmt.Errorf("check attachment files: %w", err)
	}
	if !exist {
		return ErrFileNotFound
	}
	return nil
}

type ImageAttachmentBatch struct {
	ItemIDs        []int64
	FileIDs        []int64
	Remarks        []string
	RemarksPresent []bool
}

func (batch *ImageAttachmentBatch) Add(itemID int64, images []*typesv1.ImageEvidenceAttachment) {
	for _, image := range images {
		batch.ItemIDs = append(batch.ItemIDs, itemID)
		batch.FileIDs = append(batch.FileIDs, image.GetFileId())
		batch.Remarks = append(batch.Remarks, image.GetRemarks())
		batch.RemarksPresent = append(batch.RemarksPresent, image.Remarks != nil)
	}
}

func FileReference(id int64, filename, url, mimetype string, sizeKB int32, remarks *string) *typesv1.ImageEvidenceReference {
	return &typesv1.ImageEvidenceReference{
		File: &typesv1.FileReference{
			Id:       id,
			Filename: filename,
			Url:      url,
			Mimetype: mimetype,
			SizeKb:   sizeKB,
		},
		Remarks: remarks,
	}
}
