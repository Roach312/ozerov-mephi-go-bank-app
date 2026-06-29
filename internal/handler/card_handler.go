package handler

import (
	"net/http"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// IssueCard handles POST /cards.
func (h *Handler) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req models.IssueCardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, badRequest(err))
		return
	}
	card, err := h.cards.Issue(userID, req.AccountID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

// GetCards handles GET /cards.
func (h *Handler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	cards, err := h.cards.List(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

// PayCard handles POST /cards/{cardId}/pay.
func (h *Handler) PayCard(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	cardID, err := pathInt(r, "cardId")
	if err != nil {
		writeError(w, err)
		return
	}
	var req models.CardPaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.cards.Pay(userID, cardID, req); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "payment accepted"})
}
