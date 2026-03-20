package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Offer struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Link      string  `json:"link"`
	City      string  `json:"city"`
	Domain    string  `json:"domain"`
	Salary    float64 `json:"salary"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Available bool    `json:"available"`
}

type ErasmumuClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewErasmumuClient(baseURL string) *ErasmumuClient {
	return &ErasmumuClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *ErasmumuClient) GetOffer(offerID string) (*Offer, error) {
	url := fmt.Sprintf("%s/offer/%s", c.baseURL, offerID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call erasmumu: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrOfferNotFound
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erasmumu returned status %d", resp.StatusCode)
	}

	var offer Offer
	if err := json.NewDecoder(resp.Body).Decode(&offer); err != nil {
		return nil, fmt.Errorf("failed to decode offer: %w", err)
	}

	return &offer, nil
}

var (
	ErrOfferNotFound      = errors.New("offer not found")
	ErrServiceUnavailable = errors.New("service unavailable")
)

// GetOffers fetches offers from Erasmumu filtered by city and/or domain.
// At least one filter must be non-empty (Erasmumu requirement).
// Returns ErrServiceUnavailable when Erasmumu cannot be reached or times out.
func (c *ErasmumuClient) GetOffers(ctx context.Context, city, domain string) ([]*Offer, error) {
	params := url.Values{}
	if city != "" {
		params.Set("city", city)
	}
	if domain != "" {
		params.Set("domain", domain)
	}
	if len(params) == 0 {
		return nil, fmt.Errorf("at least one of city or domain is required")
	}

	reqURL := fmt.Sprintf("%s/offer?%s", c.baseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Distinguish timeout / context cancellation from other network errors.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, fmt.Errorf("%w: erasmumu timed out", ErrServiceUnavailable)
		}
		return nil, fmt.Errorf("%w: %s", ErrServiceUnavailable, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erasmumu returned status %d", resp.StatusCode)
	}

	var offers []*Offer
	if err := json.NewDecoder(resp.Body).Decode(&offers); err != nil {
		return nil, fmt.Errorf("failed to decode offers: %w", err)
	}

	return offers, nil
}
