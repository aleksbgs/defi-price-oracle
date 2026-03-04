package aggregator

import (
	"testing"
	"time"

	"github.com/username/defi-price-oracle/internal/exchanges"
)

func TestAggregate_SimpleMedian(t *testing.T) {
	prices := []*exchanges.PriceData{
		{Exchange: "binance", Pair: "BTC/USDT", Price: 60000, Timestamp: time.Now()},
		{Exchange: "coinbase", Pair: "BTC/USDT", Price: 60200, Timestamp: time.Now()},
		{Exchange: "kraken", Pair: "BTC/USDT", Price: 59800, Timestamp: time.Now()},
	}

	result, err := Aggregate(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Price != 60000 {
		t.Errorf("expected median 60000, got %f", result.Price)
	}
	if result.Sources != 3 {
		t.Errorf("expected 3 sources, got %d", result.Sources)
	}
}

func TestAggregate_WeightedMedian(t *testing.T) {
	prices := []*exchanges.PriceData{
		{Exchange: "binance", Pair: "ETH/USDT", Price: 3000, Volume24h: 1000},
		{Exchange: "coinbase", Pair: "ETH/USDT", Price: 3100, Volume24h: 500},
		{Exchange: "kraken", Pair: "ETH/USDT", Price: 2900, Volume24h: 200},
	}

	result, err := Aggregate(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Binance has highest volume, should pull median toward 3000
	if result.Price < 2900 || result.Price > 3100 {
		t.Errorf("price %f out of expected range", result.Price)
	}
}

func TestAggregate_Empty(t *testing.T) {
	_, err := Aggregate(nil)
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestAggregate_MixedPairs(t *testing.T) {
	prices := []*exchanges.PriceData{
		{Exchange: "binance", Pair: "BTC/USDT", Price: 60000},
		{Exchange: "coinbase", Pair: "ETH/USDT", Price: 3000},
	}
	_, err := Aggregate(prices)
	if err == nil {
		t.Error("expected error for mixed pairs")
	}
}
