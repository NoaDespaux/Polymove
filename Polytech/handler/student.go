package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"polymove/polytech/models"
	"polymove/polytech/repository"
	"polymove/polytech/service"
)

type StudentHandler struct {
	service *service.StudentService
}

func NewStudentHandler(service *service.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

func (h *StudentHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/student", h.HandleStudentCollection)
	mux.HandleFunc("/student/", h.HandleStudentItem)
}

func (h *StudentHandler) HandleStudentCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createStudent(w, r)
	case http.MethodGet:
		h.getStudentsByDomain(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *StudentHandler) HandleStudentItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/student/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getStudentByID(w, id)
	case http.MethodPut:
		h.updateStudent(w, r, id)
	case http.MethodDelete:
		h.deleteStudent(w, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *StudentHandler) createStudent(w http.ResponseWriter, r *http.Request) {
	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := h.service.CreateStudent(&student); err != nil {
		if isValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, "student creation failed")
		}
		return
	}

	writeJSON(w, http.StatusCreated, student)
}

func (h *StudentHandler) getStudentsByDomain(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	if domain == "" {
		writeError(w, http.StatusBadRequest, "domain query param is required")
		return
	}

	students, err := h.service.GetStudentsByDomain(domain)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db query failed")
		return
	}

	writeJSON(w, http.StatusOK, students)
}

func (h *StudentHandler) getStudentByID(w http.ResponseWriter, id int64) {
	student, err := h.service.GetStudentByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "student not found")
		} else {
			writeError(w, http.StatusInternalServerError, "db query failed")
		}
		return
	}

	writeJSON(w, http.StatusOK, student)
}

func (h *StudentHandler) updateStudent(w http.ResponseWriter, r *http.Request, id int64) {
	var update models.StudentUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	student, err := h.service.UpdateStudent(id, &update)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "student not found")
		} else if errors.Is(err, repository.ErrNoFieldsToUpdate) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, "db update failed")
		}
		return
	}

	writeJSON(w, http.StatusOK, student)
}

func (h *StudentHandler) deleteStudent(w http.ResponseWriter, id int64) {
	err := h.service.DeleteStudent(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "student not found")
		} else {
			writeError(w, http.StatusInternalServerError, "db delete failed")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
