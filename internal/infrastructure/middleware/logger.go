package middleware

import (
	"context"
	"net/http"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type contextKey struct{}

func NewLoggerMiddleware(logger *otelzap.Logger) Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), contextKey{}, logger))
			next.ServeHTTP(w, r)
		}
	}
}
