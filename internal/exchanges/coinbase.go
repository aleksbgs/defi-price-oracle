package exchanges

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const coinbaseBaseURL = "https://api.coinbase.com/v2"

type CoinbaseClient struct {
	httpClient *http.Client
	apiKey     string
}

func NewCoinbaseClient(apiKey string) *CoinbaseClient {
	return &CoinbaseClient{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		apiKey:     apiKey,
	}
}

func (c *CoinbaseClient) Name() string { return "coinbase" }

func (c *CoinbaseClient) FetchPrice(ctx context.Context, pair string) (*PriceData, error) {
	// BTC/USDT -> BTC-USDT
	symbol := strings.ReplaceAll(pair, "/", "-")

	url := fmt.Sprintf("%s/prices/%s/spot", coinbaseBaseURL, symbol)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("coinbase: create request: %w", err)
	}
	req.Header.Set("CB-VERSION", "2016-02-18")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("coinbase: http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coinbase: unexpected status %d", resp.StatusCode)
	}

	var result struct {
		Data struct {
			Amount   string `json:"amount"`
			Currency string `json:"currency"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("coinbase: decode response: %w", err)
	}

	price, err := strconv.ParseFloat(result.Data.Amount, 64)
	if err != nil {
		return nil, fmt.Errorf("coinbase: parse price: %w", err)
	}

	return &PriceData{
		Exchange:  c.Name(),
		Pair:      pair,
		Price:     price,
		Volume24h: 0, // not available on this endpoint
		Timestamp: time.Now().UTC(),
	}, nil
}
