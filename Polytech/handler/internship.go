package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"polymove/polytech/client"
	"polymove/polytech/models"
	"polymove/polytech/repository"
	"polymove/polytech/service"
)

type InternshipHandler struct {
	service *service.InternshipService
}

func NewInternshipHandler(service *service.InternshipService) *InternshipHandler {
	return &InternshipHandler{service: service}
}

func (h *InternshipHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/internship", h.handleInternshipCollection)
	mux.HandleFunc("/internship/", h.handleInternshipItem)
}

func (h *InternshipHandler) handleInternshipCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.registerInternship(w, r)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *InternshipHandler) handleInternshipItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/internship/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if r.Method == http.MethodGet {
		h.getInternshipByID(w, id)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *InternshipHandler) registerInternship(w http.ResponseWriter, r *http.Request) {
	var req models.InternshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.StudentID <= 0 {
		writeError(w, http.StatusBadRequest, "studentId is required")
		return
	}
	if strings.TrimSpace(req.OfferID) == "" {
		writeError(w, http.StatusBadRequest, "offerId is required")
		return
	}

	internship, err := h.service.RegisterInternship(&req)
	if err != nil {
		if errors.Is(err, service.ErrOfferNotFound) {
			writeError(w, http.StatusNotFound, "offer not found")
			return
		}
		if errors.Is(err, service.ErrStudentNotFound) {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		if errors.Is(err, client.ErrOfferNotFound) {
			writeError(w, http.StatusNotFound, "offer not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "registration failed")
		return
	}

	writeJSON(w, http.StatusCreated, internship)
}

func (h *InternshipHandler) getInternshipByID(w http.ResponseWriter, id int64) {
	internship, err := h.service.GetInternshipByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "internship not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "db query failed")
		return
	}

	writeJSON(w, http.StatusOK, internship)
}
