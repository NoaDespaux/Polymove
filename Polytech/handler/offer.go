package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	pb "polymove/mi8/pb"
	"polymove/polytech/client"
)

// Timeouts for downstream calls.
const (
	erasmumuTimeout  = 5 * time.Second
	mi8EnrichTimeout = 3 * time.Second
)

// NewsItem is a simplified news representation used in enriched offers.
type NewsItem struct {
	Title string `json:"title"`
}

// OfferScores holds the city score breakdown included in an enriched offer.
type OfferScores struct {
	QualityOfLife int32 `json:"quality_of_life"`
	Economy       int32 `json:"economy"`
	Culture       int32 `json:"culture"`
	Safety        int32 `json:"safety"`
}

// EnrichedOffer combines Erasmumu offer data with MI8 city scores and news.
type EnrichedOffer struct {
	ID         string       `json:"id"`
	Title      string       `json:"title"`
	Link       string       `json:"link"`
	City       string       `json:"city"`
	Domain     string       `json:"domain"`
	Salary     float64      `json:"salary"`
	StartDate  string       `json:"startDate"`
	EndDate    string       `json:"endDate"`
	Available  bool         `json:"available"`
	Scores     *OfferScores `json:"scores,omitempty"`
	LatestNews []NewsItem   `json:"latest_news"`
}

// AggregatedOffersHandler handles GET /offers — the API Aggregation endpoint.
type AggregatedOffersHandler struct {
	erasmumu *client.ErasmumuClient
	mi8      *client.MI8Client
}

func NewAggregatedOffersHandler(erasmumu *client.ErasmumuClient, mi8 *client.MI8Client) *AggregatedOffersHandler {
	return &AggregatedOffersHandler{erasmumu: erasmumu, mi8: mi8}
}

func (h *AggregatedOffersHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/offers", h.handleOffers)
}

// handleOffers handles:
//
//	GET /offers?limit=10&city=Paris&domain=IT
func (h *AggregatedOffersHandler) handleOffers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	city := r.URL.Query().Get("city")
	domain := r.URL.Query().Get("domain")

	if city == "" && domain == "" {
		writeError(w, http.StatusBadRequest, "at least one of 'city' or 'domain' query parameter is required")
		return
	}

	// 1. Fetch offers from Erasmumu with a hard deadline.
	//    If Erasmumu is down or too slow the request fails fast with 502.
	erasmumuCtx, erasmumuCancel := context.WithTimeout(r.Context(), erasmumuTimeout)
	defer erasmumuCancel()

	offers, err := h.erasmumu.GetOffers(erasmumuCtx, city, domain)
	if err != nil {
		if errors.Is(err, client.ErrServiceUnavailable) {
			log.Printf("[offers] erasmumu unavailable: %v", err)
			writeError(w, http.StatusBadGateway, "offers service is currently unavailable")
			return
		}
		log.Printf("[offers] erasmumu error: %v", err)
		writeError(w, http.StatusBadGateway, "failed to fetch offers")
		return
	}

	// 2. Apply limit.
	if limit < len(offers) {
		offers = offers[:limit]
	}

	// 3–5. Parallel MI8 enrichment.
	mi8Ctx, mi8Cancel := context.WithTimeout(r.Context(), mi8EnrichTimeout)
	defer mi8Cancel()

	enriched := enrichOffers(mi8Ctx, h.mi8, offers)

	writeJSON(w, http.StatusOK, map[string]any{"offers": enriched})
}

// enrichOffers fetches city scores and latest news from MI8 for all unique
// cities in the offer list using 2N parallel gRPC calls, then assembles and
// returns the enriched offer slice.  Missing MI8 data is non-fatal.
func enrichOffers(ctx context.Context, mi8 *client.MI8Client, offers []*client.Offer) []EnrichedOffer {
	// Collect unique cities.
	citySet := make(map[string]struct{})
	for _, o := range offers {
		if o.City != "" {
			citySet[o.City] = struct{}{}
		}
	}

	type cityEnrichment struct {
		scores *pb.Scores
		news   []NewsItem
	}

	// Pre-allocate one entry per city so goroutines reference a stable pointer.
	enrichmentCache := make(map[string]*cityEnrichment, len(citySet))
	for cityName := range citySet {
		enrichmentCache[cityName] = &cityEnrichment{news: []NewsItem{}}
	}

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for cityName := range citySet {
		wg.Add(2)

		// Goroutine A: city score
		go func(name string) {
			defer wg.Done()
			cs, err := mi8.GetCityScore(ctx, name)
			if err != nil {
				log.Printf("[offers] MI8 city score unavailable for %q: %v", name, err)
				return
			}
			if cs != nil && cs.Scores != nil {
				mu.Lock()
				enrichmentCache[name].scores = cs.Scores
				mu.Unlock()
			}
		}(cityName)

		// Goroutine B: latest news — runs concurrently with goroutine A.
		go func(name string) {
			defer wg.Done()
			newsItems, err := mi8.GetLatestNewsInCity(ctx, name, 3)
			if err != nil {
				log.Printf("[offers] MI8 news unavailable for %q: %v", name, err)
				return
			}
			items := make([]NewsItem, 0, len(newsItems))
			for _, n := range newsItems {
				items = append(items, NewsItem{Title: n.Name})
			}
			mu.Lock()
			enrichmentCache[name].news = items
			mu.Unlock()
		}(cityName)
	}
	wg.Wait()

	// Assemble enriched offers.
	enriched := make([]EnrichedOffer, 0, len(offers))
	for _, o := range offers {
		eo := EnrichedOffer{
			ID:         o.ID,
			Title:      o.Title,
			Link:       o.Link,
			City:       o.City,
			Domain:     o.Domain,
			Salary:     o.Salary,
			StartDate:  o.StartDate,
			EndDate:    o.EndDate,
			Available:  o.Available,
			LatestNews: []NewsItem{},
		}
		if data, ok := enrichmentCache[o.City]; ok {
			if data.scores != nil {
				eo.Scores = &OfferScores{
					QualityOfLife: data.scores.QualityOfLife,
					Economy:       data.scores.Economy,
					Culture:       data.scores.Culture,
					Safety:        data.scores.Safety,
				}
			}
			eo.LatestNews = data.news
		}
		enriched = append(enriched, eo)
	}
	return enriched
}
