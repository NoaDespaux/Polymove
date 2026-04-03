package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"polymove/erasmumu/models"
	"polymove/erasmumu/repository"
	"polymove/erasmumu/service"
)

type OfferHandler struct {
	service *service.OfferService
}

func NewOfferHandler(service *service.OfferService) *OfferHandler {
	return &OfferHandler{service: service}
}

func (h *OfferHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/offer", h.handleOfferCollection)
	mux.HandleFunc("/offer/", h.handleOfferItem)
}

func (h *OfferHandler) handleOfferCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createOffer(w, r)
	case http.MethodGet:
		h.getOffers(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *OfferHandler) handleOfferItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/offer/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getOfferByID(w, r, id)
	case http.MethodPut:
		h.updateOffer(w, r, id)
	case http.MethodDelete:
		h.deleteOffer(w, r, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *OfferHandler) createOffer(w http.ResponseWriter, r *http.Request) {
	var offer models.Offer
	if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	ctx, cancel := service.DefaultContext()
	defer cancel()

	if err := h.service.CreateOffer(ctx, &offer); err != nil {
		if isValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "offer creation failed")
		return
	}

	writeJSON(w, http.StatusCreated, offer)
}

func (h *OfferHandler) getOffers(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	city := strings.TrimSpace(r.URL.Query().Get("city"))

	if domain == "" && city == "" {
		writeError(w, http.StatusBadRequest, service.ErrFilterRequired.Error())
		return
	}

	ctx, cancel := service.DefaultContext()
	defer cancel()

	var (
		offers []*models.Offer
		err    error
	)

	switch {
	case domain != "" && city != "":
		offers, err = h.service.GetOffersByDomain(ctx, domain)
		if err == nil {
			offers = filterByCity(offers, city)
		}
	case domain != "":
		offers, err = h.service.GetOffersByDomain(ctx, domain)
	case city != "":
		offers, err = h.service.GetOffersByCity(ctx, city)
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "db query failed")
		return
	}

	writeJSON(w, http.StatusOK, offers)
}

func (h *OfferHandler) getOfferByID(w http.ResponseWriter, r *http.Request, id string) {
	ctx, cancel := service.DefaultContext()
	defer cancel()

	offer, err := h.service.GetOfferByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "offer not found")
			return
		}
		if errors.Is(err, repository.ErrInvalidID) {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		writeError(w, http.StatusInternalServerError, "db query failed")
		return
	}

	writeJSON(w, http.StatusOK, offer)
}

func (h *OfferHandler) updateOffer(w http.ResponseWriter, r *http.Request, id string) {
	var update models.OfferUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	ctx, cancel := service.DefaultContext()
	defer cancel()

	offer, err := h.service.UpdateOffer(ctx, id, &update)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "offer not found")
			return
		}
		if errors.Is(err, repository.ErrNoFieldsToUpdate) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, repository.ErrInvalidID) {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		writeError(w, http.StatusInternalServerError, "db update failed")
		return
	}

	writeJSON(w, http.StatusOK, offer)
}

func (h *OfferHandler) deleteOffer(w http.ResponseWriter, r *http.Request, id string) {
	ctx, cancel := service.DefaultContext()
	defer cancel()

	if err := h.service.DeleteOffer(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "offer not found")
			return
		}
		if errors.Is(err, repository.ErrInvalidID) {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		writeError(w, http.StatusInternalServerError, "db delete failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isValidationError(err error) bool {
	return err == service.ErrTitleRequired ||
		err == service.ErrLinkRequired ||
		err == service.ErrCityRequired ||
		err == service.ErrDomainRequired ||
		err == service.ErrStartDateRequired ||
		err == service.ErrEndDateRequired ||
		err == service.ErrSalaryInvalid
}

func filterByCity(offers []*models.Offer, city string) []*models.Offer {
	if city == "" {
		return offers
	}
	filtered := make([]*models.Offer, 0, len(offers))
	for _, offer := range offers {
		if strings.EqualFold(offer.City, city) {
			filtered = append(filtered, offer)
		}
	}
	return filtered
}
