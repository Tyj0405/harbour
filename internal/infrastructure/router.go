package infrastructure

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/validate"
	"github.com/alexedwards/scs/v2"
	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	"github.com/anchoranger/harbour/internal/auth/handlers"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

func RegisterHandlers(mux *http.ServeMux, db *database.Pool, session *scs.SessionManager) {
	checker := grpchealth.NewStaticChecker(
		"harbour.auth.v1.AuthService",
	)
	mux.Handle(grpchealth.NewHandler(checker))
	mux.Handle(authv1connect.NewAuthServiceHandler(handlers.NewServiceHandler(db, session), connect.WithInterceptors(validate.NewInterceptor())))
}
