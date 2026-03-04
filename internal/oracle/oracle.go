package oracle

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/username/defi-price-oracle/internal/aggregator"
	"github.com/username/defi-price-oracle/internal/contracts"
	"github.com/username/defi-price-oracle/internal/exchanges"
)

// Config holds oracle runtime configuration.
type Config struct {
	Pairs          []string
	UpdateInterval time.Duration
}

// Oracle fetches prices from exchanges, aggregates them, and publishes to the smart contract.
type Oracle struct {
	exchanges      []exchanges.Exchange
	contractClient *contracts.OracleClient
	redisClient    *redis.Client
	cfg            Config
	logger         *slog.Logger
}

func New(
	exch []exchanges.Exchange,
	cc *contracts.OracleClient,
	rdb *redis.Client,
	cfg Config,
	logger *slog.Logger,
) *Oracle {
	return &Oracle{
		exchanges:      exch,
		contractClient: cc,
		redisClient:    rdb,
		cfg:            cfg,
		logger:         logger,
	}
}

// Run starts the oracle price update loop. Blocks until ctx is cancelled.
func (o *Oracle) Run(ctx context.Context) error {
	ticker := time.NewTicker(o.cfg.UpdateInterval)
	defer ticker.Stop()

	o.logger.Info("oracle started", "pairs", o.cfg.Pairs, "interval", o.cfg.UpdateInterval)

	// Run immediately on start, then on each tick.
	if err := o.updateAll(ctx); err != nil {
		o.logger.Warn("initial update failed", "err", err)
	}

	for {
		select {
		case <-ctx.Done():
			o.logger.Info("oracle shutting down")
			return ctx.Err()
		case <-ticker.C:
			if err := o.updateAll(ctx); err != nil {
				o.logger.Warn("price update cycle failed", "err", err)
			}
		}
	}
}

// GetCachedPrice returns the latest aggregated price from Redis cache.
func (o *Oracle) GetCachedPrice(ctx context.Context, pair string) (*aggregator.AggregatedPrice, error) {
	key := cacheKey(pair)
	data, err := o.redisClient.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("no cached price for %s", pair)
	}
	if err != nil {
		return nil, fmt.Errorf("redis get: %w", err)
	}

	var ap aggregator.AggregatedPrice
	if err := json.Unmarshal(data, &ap); err != nil {
		return nil, fmt.Errorf("unmarshal cached price: %w", err)
	}
	return &ap, nil
}

func (o *Oracle) updateAll(ctx context.Context) error {
	var firstErr error
	for _, pair := range o.cfg.Pairs {
		if err := o.updatePair(ctx, pair); err != nil {
			o.logger.Error("failed to update pair", "pair", pair, "err", err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (o *Oracle) updatePair(ctx context.Context, pair string) error {
	prices, err := o.fetchAll(ctx, pair)
	if err != nil {
		return fmt.Errorf("fetch prices for %s: %w", pair, err)
	}
	if len(prices) == 0 {
		return fmt.Errorf("no prices fetched for %s", pair)
	}

	agg, err := aggregator.Aggregate(prices)
	if err != nil {
		return fmt.Errorf("aggregate %s: %w", pair, err)
	}

	o.logger.Info("aggregated price",
		"pair", pair,
		"price", agg.Price,
		"sources", agg.Sources,
		"deviation_pct", fmt.Sprintf("%.4f", agg.Deviation),
	)

	if err := o.cachePrice(ctx, agg); err != nil {
		o.logger.Warn("failed to cache price", "pair", pair, "err", err)
	}

	if o.contractClient != nil {
		if err := o.contractClient.SubmitPrice(ctx, pair, agg.Price); err != nil {
			return fmt.Errorf("submit price to contract: %w", err)
		}
		o.logger.Info("price submitted to contract", "pair", pair, "price", agg.Price)
	}

	return nil
}

func (o *Oracle) fetchAll(ctx context.Context, pair string) ([]*exchanges.PriceData, error) {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		prices []*exchanges.PriceData
	)

	for _, ex := range o.exchanges {
		wg.Add(1)
		go func(ex exchanges.Exchange) {
			defer wg.Done()
			fetchCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			data, err := ex.FetchPrice(fetchCtx, pair)
			if err != nil {
				o.logger.Warn("exchange fetch failed", "exchange", ex.Name(), "pair", pair, "err", err)
				return
			}
			mu.Lock()
			prices = append(prices, data)
			mu.Unlock()
		}(ex)
	}
	wg.Wait()

	return prices, nil
}

func (o *Oracle) cachePrice(ctx context.Context, ap *aggregator.AggregatedPrice) error {
	data, err := json.Marshal(ap)
	if err != nil {
		return err
	}
	return o.redisClient.Set(ctx, cacheKey(ap.Pair), data, 5*time.Minute).Err()
}

func cacheKey(pair string) string {
	return "oracle:price:" + strings.ReplaceAll(pair, "/", "_")
}
