package exchanges

import (
	"context"
	"time"
)

// PriceData represents a price quote from an exchange.
type PriceData struct {
	Exchange  string
	Pair      string
	Price     float64
	Volume24h float64
	Timestamp time.Time
}

// Exchange is the interface that all exchange clients must implement.
type Exchange interface {
	// Name returns the exchange identifier.
	Name() string
	// FetchPrice retrieves the current price for a trading pair (e.g. "BTC/USDT").
	FetchPrice(ctx context.Context, pair string) (*PriceData, error)
}
