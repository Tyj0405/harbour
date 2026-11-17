package common

import (
	"errors"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

var ErrFileNotFound = errors.New("attachment file does not exist")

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
