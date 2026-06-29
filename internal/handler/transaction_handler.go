package handler

import (
	"net/http"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// Transfer handles POST /transfer.
func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var req models.TransferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.tx.Transfer(userID, req); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "transfer completed"})
}

// GetTransactions handles GET /transactions.
func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	txs, err := h.tx.History(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, txs)
}
