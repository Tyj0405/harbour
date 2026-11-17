package ip

import (
	"context"

	"connectrpc.com/connect/v2"
	"google.golang.org/grpc/peer"
)

func FromContext(ctx context.Context) (string, bool) {
	info, ok := connect.CallInfoForServerContext(ctx)
	if !ok {
		return "", false
	}

	if ip := info.RequestHeader().Get("X-Forwarded-For"); ip != "" {
		return ip, true
	}
	if ip := info.RequestHeader().Get("X-Real-IP"); ip != "" {
		return ip, true
	}
	if peerCtx, ok := peer.FromContext(ctx); ok {
		return peerCtx.Addr.String(), true
	}

	return "", false
}
