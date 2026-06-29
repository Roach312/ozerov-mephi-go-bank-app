package handler

import "net/http"

// GetAnalytics handles GET /analytics.
func (h *Handler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	userID, err := h.userID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	analytics, err := h.analytics.GetAnalytics(userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, analytics)
}

// GetRate handles GET /cbr/rate.
func (h *Handler) GetRate(w http.ResponseWriter, r *http.Request) {
	rate := h.cbr.GetKeyRate()
	writeJSON(w, http.StatusOK, map[string]float64{"rate": rate})
}
