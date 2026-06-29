package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/handler"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/middleware"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/security"
)

// New builds the application HTTP router with public and protected routes.
func New(h *handler.Handler, jwt *security.JWTManager, log *logrus.Logger) http.Handler {
	r := mux.NewRouter()
	r.Use(middleware.Logging(log))

	// Public routes.
	r.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)

	// Protected routes (require a valid JWT).
	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.Auth(jwt))

	auth.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	auth.HandleFunc("/accounts", h.GetUserAccounts).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}/deposit", h.Deposit).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/withdraw", h.Withdraw).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/predict", h.PredictBalance).Methods(http.MethodGet)

	auth.HandleFunc("/cards", h.IssueCard).Methods(http.MethodPost)
	auth.HandleFunc("/cards", h.GetCards).Methods(http.MethodGet)
	auth.HandleFunc("/cards/{cardId}/pay", h.PayCard).Methods(http.MethodPost)

	auth.HandleFunc("/transfer", h.Transfer).Methods(http.MethodPost)
	auth.HandleFunc("/transactions", h.GetTransactions).Methods(http.MethodGet)

	auth.HandleFunc("/credits", h.CreateCredit).Methods(http.MethodPost)
	auth.HandleFunc("/credits", h.GetCredits).Methods(http.MethodGet)
	auth.HandleFunc("/credits/{creditId}/schedule", h.GetSchedule).Methods(http.MethodGet)

	auth.HandleFunc("/analytics", h.GetAnalytics).Methods(http.MethodGet)
	auth.HandleFunc("/cbr/rate", h.GetRate).Methods(http.MethodGet)

	return r
}
