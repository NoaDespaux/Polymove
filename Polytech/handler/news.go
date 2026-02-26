package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	pb "polymove/mi8/pb"
	"polymove/polytech/client"
)

type NewsHandler struct {
	mi8 *client.MI8Client
}

func NewNewsHandler(mi8 *client.MI8Client) *NewsHandler {
	return &NewsHandler{mi8: mi8}
}

func (h *NewsHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/news", h.handleNews)
}

// handleNews handles:
//
//	GET  /news?limit=10           → GetLatestNews
//	GET  /news?city=Paris&limit=5 → GetLatestNewsInCity
//	POST /news                    → CreateNews (forwards to MI8)
func (h *NewsHandler) handleNews(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getNews(w, r)
	case http.MethodPost:
		h.createNews(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *NewsHandler) getNews(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := int32(10)
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int32(v)
		}
	}

	city := r.URL.Query().Get("city")

	var news interface{}
	var err error

	if city != "" {
		news, err = h.mi8.GetLatestNewsInCity(r.Context(), city, limit)
	} else {
		news, err = h.mi8.GetLatestNews(r.Context(), limit)
	}

	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to fetch news from MI8: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, news)
}

func (h *NewsHandler) createNews(w http.ResponseWriter, r *http.Request) {
	var req pb.News
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	news, err := h.mi8.CreateNews(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to create news in MI8: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, news)
}
