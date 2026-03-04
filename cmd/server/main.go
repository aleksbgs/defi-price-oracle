package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	"github.com/username/defi-price-oracle/internal/contracts"
	"github.com/username/defi-price-oracle/internal/exchanges"
	"github.com/username/defi-price-oracle/internal/oracle"
	pb "github.com/username/defi-price-oracle/proto"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(os.Getenv("LOG_LEVEL")),
	}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("fatal error", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	logger.Info("connected to redis", "addr", getEnv("REDIS_ADDR", "localhost:6379"))

	// Exchanges
	exch := []exchanges.Exchange{
		exchanges.NewBinanceClient(os.Getenv("BINANCE_API_KEY")),
		exchanges.NewCoinbaseClient(os.Getenv("COINBASE_API_KEY")),
		exchanges.NewKrakenClient(os.Getenv("KRAKEN_API_KEY")),
	}

	// Smart contract client (optional – skip if not configured)
	var contractClient *contracts.OracleClient
	if rpcURL := os.Getenv("ETH_RPC_URL"); rpcURL != "" {
		var err error
		contractClient, err = contracts.NewOracleClient(
			rpcURL,
			os.Getenv("ETH_PRIVATE_KEY"),
			os.Getenv("CONTRACT_ADDRESS"),
		)
		if err != nil {
			logger.Warn("contract client init failed, running without on-chain publishing", "err", err)
		} else {
			logger.Info("contract client initialized", "address", os.Getenv("CONTRACT_ADDRESS"))
		}
	}

	// Oracle
	interval, _ := time.ParseDuration(getEnv("PRICE_UPDATE_INTERVAL", "30s"))
	pairs := strings.Split(getEnv("SUPPORTED_PAIRS", "BTC/USDT,ETH/USDT"), ",")

	orc := oracle.New(exch, contractClient, rdb, oracle.Config{
		Pairs:          pairs,
		UpdateInterval: interval,
	}, logger)

	// gRPC server
	grpcPort := getEnv("GRPC_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		return fmt.Errorf("listen on port %s: %w", grpcPort, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOracleServiceServer(grpcServer, newGRPCHandler(orc, logger))

	errCh := make(chan error, 2)

	go func() {
		logger.Info("gRPC server listening", "port", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	go func() {
		if err := orc.Run(ctx); err != nil && err != context.Canceled {
			errCh <- fmt.Errorf("oracle run: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
		grpcServer.GracefulStop()
		return nil
	case err := <-errCh:
		return err
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
