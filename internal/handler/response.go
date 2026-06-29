package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ozerovvs/ozerov-mephi-go-bank-app/internal/apperr"
)

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Status, appErr)
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func decodeJSON(r *http.Request, dst interface{}) error {
	if r.Body == nil {
		return apperr.BadRequest("request body required")
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return apperr.BadRequest("invalid JSON body")
	}
	return nil
}

func badRequest(err error) error {
	return apperr.BadRequest(err.Error())
}

func badRequestMsg(msg string) error {
	return apperr.BadRequest(msg)
}
