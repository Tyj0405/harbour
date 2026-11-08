package middleware

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
)

func NewSessionMiddleware(sessionManager *scs.SessionManager) Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return sessionManager.LoadAndSave(next).ServeHTTP
	}
}
