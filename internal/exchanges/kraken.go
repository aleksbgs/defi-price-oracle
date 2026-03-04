package exchanges

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const krakenBaseURL = "https://api.kraken.com/0/public"

// krakenPairMap translates common pair names to Kraken symbols.
var krakenPairMap = map[string]string{
	"BTC/USDT": "XBTUSDT",
	"ETH/USDT": "ETHUSDT",
	"SOL/USDT": "SOLUSDT",
}

type KrakenClient struct {
	httpClient *http.Client
	apiKey     string
}

func NewKrakenClient(apiKey string) *KrakenClient {
	return &KrakenClient{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		apiKey:     apiKey,
	}
}

func (k *KrakenClient) Name() string { return "kraken" }

func (k *KrakenClient) FetchPrice(ctx context.Context, pair string) (*PriceData, error) {
	symbol, ok := krakenPairMap[strings.ToUpper(pair)]
	if !ok {
		symbol = strings.ReplaceAll(pair, "/", "")
	}

	url := fmt.Sprintf("%s/Ticker?pair=%s", krakenBaseURL, symbol)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("kraken: create request: %w", err)
	}

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kraken: http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kraken: unexpected status %d", resp.StatusCode)
	}

	var result struct {
		Error  []string                       `json:"error"`
		Result map[string]krakenTickerResult  `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("kraken: decode response: %w", err)
	}
	if len(result.Error) > 0 {
		return nil, fmt.Errorf("kraken: api error: %v", result.Error)
	}

	var ticker krakenTickerResult
	for _, v := range result.Result {
		ticker = v
		break
	}

	if len(ticker.C) == 0 {
		return nil, fmt.Errorf("kraken: no price data for pair %s", pair)
	}

	var price float64
	fmt.Sscanf(ticker.C[0], "%f", &price)

	var volume float64
	if len(ticker.V) > 1 {
		fmt.Sscanf(ticker.V[1], "%f", &volume)
	}

	return &PriceData{
		Exchange:  k.Name(),
		Pair:      pair,
		Price:     price,
		Volume24h: volume,
		Timestamp: time.Now().UTC(),
	}, nil
}

type krakenTickerResult struct {
	C []string `json:"c"` // last trade closed [price, lot volume]
	V []string `json:"v"` // volume [today, last 24h]
}
