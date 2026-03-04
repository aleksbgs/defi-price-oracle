package aggregator

import (
	"fmt"
	"math"
	"sort"

	"github.com/username/defi-price-oracle/internal/exchanges"
)

// AggregatedPrice is the result of combining prices from multiple exchanges.
type AggregatedPrice struct {
	Pair      string
	Price     float64
	Sources   int
	Deviation float64 // percentage std dev across sources
}

// Aggregate computes the volume-weighted median price from multiple PriceData points.
// Falls back to simple median if volume data is unavailable.
func Aggregate(prices []*exchanges.PriceData) (*AggregatedPrice, error) {
	if len(prices) == 0 {
		return nil, fmt.Errorf("aggregator: no price data provided")
	}

	pair := prices[0].Pair
	for _, p := range prices {
		if p.Pair != pair {
			return nil, fmt.Errorf("aggregator: mixed pairs in input (%s vs %s)", pair, p.Pair)
		}
	}

	price := weightedMedian(prices)
	dev := stdDevPercent(prices, price)

	return &AggregatedPrice{
		Pair:      pair,
		Price:     price,
		Sources:   len(prices),
		Deviation: dev,
	}, nil
}

// weightedMedian computes a volume-weighted median.
// If all volumes are zero, falls back to a simple median.
func weightedMedian(prices []*exchanges.PriceData) float64 {
	totalVolume := 0.0
	for _, p := range prices {
		totalVolume += p.Volume24h
	}

	if totalVolume == 0 {
		return simpleMedian(prices)
	}

	// Sort by price ascending
	sorted := make([]*exchanges.PriceData, len(prices))
	copy(sorted, prices)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Price < sorted[j].Price
	})

	half := totalVolume / 2
	cumulative := 0.0
	for _, p := range sorted {
		cumulative += p.Volume24h
		if cumulative >= half {
			return p.Price
		}
	}
	return sorted[len(sorted)-1].Price
}

func simpleMedian(prices []*exchanges.PriceData) float64 {
	vals := make([]float64, len(prices))
	for i, p := range prices {
		vals[i] = p.Price
	}
	sort.Float64s(vals)
	n := len(vals)
	if n%2 == 0 {
		return (vals[n/2-1] + vals[n/2]) / 2
	}
	return vals[n/2]
}

func stdDevPercent(prices []*exchanges.PriceData, mean float64) float64 {
	if mean == 0 || len(prices) < 2 {
		return 0
	}
	sum := 0.0
	for _, p := range prices {
		diff := p.Price - mean
		sum += diff * diff
	}
	stddev := math.Sqrt(sum / float64(len(prices)))
	return (stddev / mean) * 100
}
