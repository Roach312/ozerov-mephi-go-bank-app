package handler

import (
	"net/http"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// CreateCredit handles POST /credits.
func (h *Handler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req models.CreditRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	credit, schedule, err := h.credits.Create(userID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"credit":   credit,
		"schedule": schedule,
	})
}

// GetCredits handles GET /credits.
func (h *Handler) GetCredits(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	credits, err := h.credits.List(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, credits)
}

// GetSchedule handles GET /credits/{creditId}/schedule.
func (h *Handler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	creditID, err := pathInt(r, "creditId")
	if err != nil {
		writeError(w, err)
		return
	}
	schedule, err := h.credits.Schedule(userID, creditID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, schedule)
}
