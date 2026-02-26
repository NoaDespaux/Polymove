package handler

import (
	"net/http"
	"strconv"

	"polymove/polytech/client"
)

type CityScoreHandler struct {
	mi8 *client.MI8Client
}

func NewCityScoreHandler(mi8 *client.MI8Client) *CityScoreHandler {
	return &CityScoreHandler{mi8: mi8}
}

func (h *CityScoreHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/city-score", h.handleCityScore)
	mux.HandleFunc("/city-score/top", h.handleTopCities)
}

// GET /city-score?city=Paris
func (h *CityScoreHandler) handleCityScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	city := r.URL.Query().Get("city")
	if city == "" {
		writeError(w, http.StatusBadRequest, "city query parameter is required")
		return
	}

	score, err := h.mi8.GetCityScore(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusNotFound, "city score not found: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, score)
}

// GET /city-score/top?limit=5
func (h *CityScoreHandler) handleTopCities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := int32(5)
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int32(v)
		}
	}

	cities, err := h.mi8.GetTopCities(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to fetch top cities: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, cities)
}
