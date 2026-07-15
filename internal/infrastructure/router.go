package infrastructure

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/validate"
	"github.com/alexedwards/scs/v2"
	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	"github.com/anchoranger/harbour/internal/router"
	"gorm.io/gorm"
)

func RegisterHandlers(mux *http.ServeMux, db *gorm.DB, session *scs.SessionManager) {
	checker := grpchealth.NewStaticChecker(
		"harbour.auth.v1.AuthService",
	)
	mux.Handle(grpchealth.NewHandler(checker))
	mux.Handle(authv1connect.NewAuthServiceHandler(&router.AuthServiceServer{Db: db, Session: session}, connect.WithInterceptors(validate.NewInterceptor())))
}
