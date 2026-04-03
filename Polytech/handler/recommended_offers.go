package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"polymove/polytech/client"
	"polymove/polytech/repository"
	"polymove/polytech/service"
)

// RecommendedOffersHandler handles GET /students/:id/recommended-offers.
// It combines student profile data (local DB), matching offers (Erasmumu),
// and city intelligence (MI8) into a single personalised response.
type RecommendedOffersHandler struct {
	students      *service.StudentService
	notifications *service.NotificationService
	erasmumu      *client.ErasmumuClient
	mi8           *client.MI8Client
}

func NewRecommendedOffersHandler(
	students *service.StudentService,
	notifications *service.NotificationService,
	erasmumu *client.ErasmumuClient,
	mi8 *client.MI8Client,
) *RecommendedOffersHandler {
	return &RecommendedOffersHandler{
		students:      students,
		notifications: notifications,
		erasmumu:      erasmumu,
		mi8:           mi8,
	}
}

func (h *RecommendedOffersHandler) RegisterRoutes(mux *http.ServeMux) {
	// The /students/ prefix catches /students/:id/recommended-offers as well
	// as the existing /student/ routes (note the plural vs singular difference).
	mux.HandleFunc("/students/", h.handleStudentRoutes)
}

func (h *RecommendedOffersHandler) handleStudentRoutes(w http.ResponseWriter, r *http.Request) {
	// Expected paths:
	//   - /students/<id>/recommended-offers
	//   - /students/<id>/notifications
	trimmed := strings.TrimPrefix(r.URL.Path, "/students/")
	parts := strings.SplitN(trimmed, "/", 2)

	if len(parts) != 2 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	studentID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || studentID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid student id")
		return
	}

	switch parts[1] {
	case "recommended-offers":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.recommendedOffers(w, r, studentID)
	case "notifications":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.studentNotifications(w, studentID)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (h *RecommendedOffersHandler) studentNotifications(w http.ResponseWriter, studentID int64) {
	notifications, err := h.notifications.GetStudentNotifications(studentID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			writeError(w, http.StatusNotFound, "student not found")
		case errors.Is(err, service.ErrStudentIDInvalid):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "db query failed")
		}
		return
	}

	writeJSON(w, http.StatusOK, notifications)
}

func (h *RecommendedOffersHandler) recommendedOffers(w http.ResponseWriter, r *http.Request, studentID int64) {
	// --- query params ---
	limit := 5
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	sortBy := strings.TrimSpace(r.URL.Query().Get("sort_by"))

	// 1. Retrieve student from the local database.
	student, err := h.students.GetStudentByID(studentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "student not found")
			return
		}
		log.Printf("[recommended-offers] db error for student %d: %v", studentID, err)
		writeError(w, http.StatusInternalServerError, "failed to retrieve student")
		return
	}

	// 2. Fetch offers from Erasmumu matching the student's domain.
	erasmumuCtx, erasmumuCancel := context.WithTimeout(r.Context(), erasmumuTimeout)
	defer erasmumuCancel()

	offers, err := h.erasmumu.GetOffers(erasmumuCtx, "", student.Domain)
	if err != nil {
		if errors.Is(err, client.ErrServiceUnavailable) {
			log.Printf("[recommended-offers] erasmumu unavailable: %v", err)
			writeError(w, http.StatusBadGateway, "offers service is currently unavailable")
			return
		}
		log.Printf("[recommended-offers] erasmumu error: %v", err)
		writeError(w, http.StatusBadGateway, "failed to fetch offers")
		return
	}

	// 3. Enrich all offers with MI8 city scores and latest news (parallel).
	mi8Ctx, mi8Cancel := context.WithTimeout(r.Context(), mi8EnrichTimeout)
	defer mi8Cancel()

	enriched := enrichOffers(mi8Ctx, h.mi8, offers)

	// 4. Sort by score category (descending) if requested.
	if sortBy != "" {
		scoreOf := scoreSelector(sortBy)
		if scoreOf == nil {
			writeError(w, http.StatusBadRequest, "invalid sort_by: must be one of safety, economy, quality_of_life, culture")
			return
		}
		sort.Slice(enriched, func(i, j int) bool {
			return scoreOf(enriched[i]) > scoreOf(enriched[j])
		})
	}

	// 5. Apply limit.
	if limit < len(enriched) {
		enriched = enriched[:limit]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"student": student,
		"offers":  enriched,
	})
}

// scoreSelector returns a function that extracts the requested score field.
// Returns nil for unknown sort_by values.
func scoreSelector(sortBy string) func(EnrichedOffer) int32 {
	switch sortBy {
	case "safety":
		return func(o EnrichedOffer) int32 {
			if o.Scores == nil {
				return 0
			}
			return o.Scores.Safety
		}
	case "economy":
		return func(o EnrichedOffer) int32 {
			if o.Scores == nil {
				return 0
			}
			return o.Scores.Economy
		}
	case "quality_of_life":
		return func(o EnrichedOffer) int32 {
			if o.Scores == nil {
				return 0
			}
			return o.Scores.QualityOfLife
		}
	case "culture":
		return func(o EnrichedOffer) int32 {
			if o.Scores == nil {
				return 0
			}
			return o.Scores.Culture
		}
	default:
		return nil
	}
}
