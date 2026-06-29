package handler

import (
	"net/http"
	"strconv"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/models"
)

// CreateAccount handles POST /accounts.
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	acc, err := h.accounts.Create(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

// GetUserAccounts handles GET /accounts.
func (h *Handler) GetUserAccounts(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	accounts, err := h.accounts.List(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, accounts)
}

// Deposit handles POST /accounts/{accountId}/deposit.
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	h.balanceOp(w, r, true)
}

// Withdraw handles POST /accounts/{accountId}/withdraw.
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	h.balanceOp(w, r, false)
}

func (h *Handler) balanceOp(w http.ResponseWriter, r *http.Request, deposit bool) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	accountID, err := pathInt(r, "accountId")
	if err != nil {
		writeError(w, err)
		return
	}
	var req models.AmountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, badRequest(err))
		return
	}

	var acc *models.Account
	if deposit {
		acc, err = h.accounts.Deposit(userID, accountID, req.Amount)
	} else {
		acc, err = h.accounts.Withdraw(userID, accountID, req.Amount)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

// PredictBalance handles GET /accounts/{accountId}/predict?days=N.
func (h *Handler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	accountID, err := pathInt(r, "accountId")
	if err != nil {
		writeError(w, err)
		return
	}

	days := int64(30)
	if v := r.URL.Query().Get("days"); v != "" {
		parsed, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil {
			writeError(w, badRequestMsg("invalid days parameter"))
			return
		}
		days = parsed
	}

	prediction, err := h.analytics.PredictBalance(userID, accountID, days)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, prediction)
}
