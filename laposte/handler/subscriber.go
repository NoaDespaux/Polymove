package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"polymove/laposte/models"
	"polymove/laposte/repository"
	"polymove/laposte/service"
)

type SubscriberHandler struct {
	service *service.SubscriberService
}

func NewSubscriberHandler(service *service.SubscriberService) *SubscriberHandler {
	return &SubscriberHandler{service: service}
}

func (h *SubscriberHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/subscribers/", h.HandleSubscriber)
}

func (h *SubscriberHandler) HandleSubscriber(w http.ResponseWriter, r *http.Request) {
	studentID, err := parseID(r.URL.Path, "/subscribers/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid studentId")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getSubscriber(w, studentID)
	case http.MethodPut:
		h.updateSubscriber(w, r, studentID)
	case http.MethodDelete:
		h.deleteSubscriber(w, studentID)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *SubscriberHandler) getSubscriber(w http.ResponseWriter, studentID int64) {
	subscriber, err := h.service.GetSubscriber(studentID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subscriber)
}

func (h *SubscriberHandler) updateSubscriber(w http.ResponseWriter, r *http.Request, studentID int64) {
	var update models.SubscriberUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	subscriber, err := h.service.UpdateSubscriber(studentID, &update)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, subscriber)
}

func (h *SubscriberHandler) deleteSubscriber(w http.ResponseWriter, studentID int64) {
	if err := h.service.DeleteSubscriber(studentID); err != nil {
		h.handleServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriberHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "subscriber not found")
	case errors.Is(err, repository.ErrNoFieldsToUpdate):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrDomainRequired),
		errors.Is(err, service.ErrContactRequired),
		errors.Is(err, service.ErrInvalidChannel),
		errors.Is(err, service.ErrStudentIDInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func parseID(path, prefix string) (int64, error) {
	if !strings.HasPrefix(path, prefix) {
		return 0, errors.New("invalid path")
	}
	idStr := strings.TrimPrefix(path, prefix)
	if idStr == "" {
		return 0, errors.New("missing id")
	}
	if strings.Contains(idStr, "/") {
		return 0, errors.New("invalid id")
	}
	return strconv.ParseInt(idStr, 10, 64)
}
