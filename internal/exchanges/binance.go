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

const binanceBaseURL = "https://api.binance.com"

type BinanceClient struct {
	httpClient *http.Client
	apiKey     string
}

func NewBinanceClient(apiKey string) *BinanceClient {
	return &BinanceClient{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		apiKey:     apiKey,
	}
}

func (b *BinanceClient) Name() string { return "binance" }

func (b *BinanceClient) FetchPrice(ctx context.Context, pair string) (*PriceData, error) {
	symbol := strings.ReplaceAll(pair, "/", "")

	url := fmt.Sprintf("%s/api/v3/ticker/24hr?symbol=%s", binanceBaseURL, symbol)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("binance: create request: %w", err)
	}
	if b.apiKey != "" {
		req.Header.Set("X-MBX-APIKEY", b.apiKey)
	}

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("binance: http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance: unexpected status %d", resp.StatusCode)
	}

	var result struct {
		LastPrice string `json:"lastPrice"`
		Volume    string `json:"volume"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("binance: decode response: %w", err)
	}

	price, err := strconv.ParseFloat(result.LastPrice, 64)
	if err != nil {
		return nil, fmt.Errorf("binance: parse price: %w", err)
	}
	volume, _ := strconv.ParseFloat(result.Volume, 64)

	return &PriceData{
		Exchange:  b.Name(),
		Pair:      pair,
		Price:     price,
		Volume24h: volume,
		Timestamp: time.Now().UTC(),
	}, nil
}
