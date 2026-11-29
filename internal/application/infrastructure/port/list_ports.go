package port

import (
	"context"

	portv1 "github.com/anchoranger/harbour/gen/harbour/port/v1"
)

func (handler *PortHandler) ListPorts(ctx context.Context, request *portv1.ListPortsRequest) (*portv1.ListPortsResponse, error) {
}
