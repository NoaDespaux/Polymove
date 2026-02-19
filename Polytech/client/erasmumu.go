package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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

var ErrOfferNotFound = errors.New("offer not found")
