package middleware

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type Middleware func(next http.HandlerFunc) http.HandlerFunc

type Middlewares []Middleware

func GetMiddlewares(logger *otelzap.Logger, sessionManager *scs.SessionManager) Middlewares {
	return []Middleware{
		NewLoggerMiddleware(logger),
		NewSessionMiddleware(sessionManager),
	}
}

func (m Middlewares) Then(h http.HandlerFunc) http.HandlerFunc {
	for i := range m {
		h = m[len(m)-1-i](h)
	}
	return h
}
