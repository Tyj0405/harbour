package infrastructure

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/validate"
	"github.com/alexedwards/scs/v2"
	"github.com/anchoranger/harbour/gen/harbour/auth/v1/authv1connect"
	"github.com/anchoranger/harbour/gen/harbour/incident/v1/incidentv1connect"
	authhandlers "github.com/anchoranger/harbour/internal/auth/handlers"
	incidenthandlers "github.com/anchoranger/harbour/internal/incident/handlers"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterHandlers(mux *http.ServeMux, db *pgxpool.Pool, session *scs.SessionManager) {
	checker := grpchealth.NewStaticChecker(
		"harbour.auth.v1.AuthService",
		"harbour.incident.v1.IncidentService",
	)
	mux.Handle(grpchealth.NewHandler(checker))
	mux.Handle(authv1connect.NewAuthServiceHandler(authhandlers.NewServiceHandler(db, session), connect.WithInterceptors(validate.NewInterceptor())))
	mux.Handle(incidentv1connect.NewIncidentServiceHandler(incidenthandlers.NewServiceHandler(db, session), connect.WithInterceptors(validate.NewInterceptor())))
}
