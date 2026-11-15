package interceptor

import (
	"context"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectproto"
	"github.com/go-redis/redis_rate/v10"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/peer"
	"google.golang.org/protobuf/types/known/durationpb"
)

func NewRateLimitInterceptor(rateLimiter *redis_rate.Limiter) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			info, ok := connect.CallInfoForServerContext(ctx)
			if !ok {
				return next(ctx, spec, stream)
			}

			ip := info.RequestHeader().Get("X-Forwarded-For")
			if ip == "" {
				ip = info.RequestHeader().Get("X-Real-IP")
			}
			if ip == "" {
				if peerIp, ok := peer.FromContext(ctx); ok {
					ip = peerIp.Addr.String()
				}
			}
			if ip == "" {
				return next(ctx, spec, stream)
			}

			res, err := rateLimiter.Allow(ctx, ip, redis_rate.PerSecond(10))
			if err != nil {
				return err
			}

			if res.Allowed == 0 {
				retryAfter := res.RetryAfter / time.Second

				rateLimitErr := connect.NewError(connect.CodeResourceExhausted, "rate limited: retry later")
				retryInfo := &errdetails.RetryInfo{
					RetryDelay: durationpb.New(retryAfter),
				}
				errorDetail, err := connectproto.NewErrorDetail(retryInfo)
				if err != nil {
					return err
				}
				return rateLimitErr.WithDetail(errorDetail)
			}

			return next(ctx, spec, stream)
		}
	}
}
