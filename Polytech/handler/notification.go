package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"polymove/polytech/repository"
	"polymove/polytech/service"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

func (h *NotificationHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/notifications/", h.handleNotificationRead)
}

func (h *NotificationHandler) handleNotificationRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	notificationID, err := parseNestedID(r.URL.Path, "/notifications/", "/read")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid notification id")
		return
	}

	if err := h.service.MarkAsRead(notificationID); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "notification not found")
		case errors.Is(err, service.ErrNotificationIDInvalid):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "db update failed")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "read"})
}

func parseNestedID(path, prefix, suffix string) (int64, error) {
	if !strings.HasPrefix(path, prefix) {
		return 0, errors.New("invalid path")
	}
	if !strings.HasSuffix(path, suffix) {
		return 0, errors.New("invalid path")
	}
	idStr := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	idStr = strings.Trim(idStr, "/")
	if idStr == "" || strings.Contains(idStr, "/") {
		return 0, errors.New("invalid id")
	}
	return strconv.ParseInt(idStr, 10, 64)
}
