package common

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func Timestamp(value time.Time, record string, id int64) (*timestamppb.Timestamp, error) {
	result := timestamppb.New(value)
	if err := result.CheckValid(); err != nil {
		return nil, fmt.Errorf("%s %d has an invalid created time: %w", record, id, err)
	}
	return result, nil
}
