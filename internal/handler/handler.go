package handler

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/middleware"
	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/service"
)

// Handler bundles the service layer behind HTTP handlers.
type Handler struct {
	auth      *service.AuthService
	accounts  *service.AccountService
	cards     *service.CardService
	tx        *service.TransactionService
	credits   *service.CreditService
	analytics *service.AnalyticsService
	cbr       *service.CBRService
	log       *logrus.Logger
}

// New constructs a Handler from the application services.
func New(
	auth *service.AuthService,
	accounts *service.AccountService,
	cards *service.CardService,
	tx *service.TransactionService,
	credits *service.CreditService,
	analytics *service.AnalyticsService,
	cbr *service.CBRService,
	log *logrus.Logger,
) *Handler {
	return &Handler{
		auth:      auth,
		accounts:  accounts,
		cards:     cards,
		tx:        tx,
		credits:   credits,
		analytics: analytics,
		cbr:       cbr,
		log:       log,
	}
}

// Health is a simple liveness probe.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) userID(r *http.Request) (int64, error) {
	id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		return 0, apperr.Unauthorized("unauthorized")
	}
	return id, nil
}

func pathInt(r *http.Request, key string) (int64, error) {
	v := mux.Vars(r)[key]
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.BadRequest("invalid " + key)
	}
	return id, nil
}
