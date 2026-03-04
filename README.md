# DeFi Price Oracle Service

A production-ready price oracle that aggregates cryptocurrency prices from multiple exchanges and publishes them to blockchain smart contracts via gRPC.

## What it does

- Fetches real-time prices from multiple exchanges (Binance, Coinbase, Kraken)
- Aggregates prices using volume-weighted median algorithm
- Caches aggregated prices in Redis
- Publishes prices to Ethereum smart contracts on-chain
- Exposes a gRPC API for downstream consumers

## Architecture

```
Binance API  ─┐
Coinbase API  ─┼──► Price Aggregator ──► Redis Cache ──► gRPC API
Kraken API   ─┘         │
                         └──► Smart Contract (Ethereum)
```

## Stack

- **Go 1.22** — core service
- **gRPC + Protocol Buffers** — API layer
- **Redis 7** — price caching (5-min TTL)
- **Ethereum / go-ethereum** — on-chain price publishing
- **Solidity** — smart contract interface
- **Docker + Docker Compose** — containerized deployment

## Project Structure

```
defi-price-oracle/
├── cmd/server/
│   ├── main.go            # Entry point, wires all components
│   └── grpc_handler.go    # gRPC service handler
├── internal/
│   ├── exchanges/         # Binance, Coinbase, Kraken clients
│   ├── aggregator/        # Volume-weighted median aggregation
│   ├── oracle/            # Core oracle loop + Redis caching
│   └── contracts/         # Ethereum contract interaction + ABI encoding
├── proto/
│   └── oracle.proto       # gRPC service definition
├── docker-compose.yml
├── Dockerfile
└── .env.example
```

## gRPC API

| Method | Description |
|--------|-------------|
| `GetPrice(pair)` | Returns cached aggregated price for a trading pair |
| `UpdatePrice(pair)` | Triggers immediate price refresh from all exchanges |

## Getting Started

### Prerequisites

- Go 1.22+
- Docker and Docker Compose
- (Optional) Ethereum node / Infura key for on-chain publishing

### Run with Docker Compose

```bash
cp .env.example .env
# Edit .env with your configuration
docker compose up --build
```

### Run locally

```bash
cp .env.example .env
go run ./cmd/server
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `GRPC_PORT` | `50051` | gRPC server port |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `PRICE_UPDATE_INTERVAL` | `30s` | How often prices are refreshed |
| `SUPPORTED_PAIRS` | `BTC/USDT,ETH/USDT,SOL/USDT` | Trading pairs to track |
| `ETH_RPC_URL` | — | Ethereum node URL (optional) |
| `CONTRACT_ADDRESS` | — | On-chain oracle contract address (optional) |
| `BINANCE_API_KEY` | — | Exchange API keys (optional for public endpoints) |

> If `ETH_RPC_URL` is not set, the service runs without on-chain publishing.

## How Aggregation Works

1. Prices are fetched concurrently from all configured exchanges (5s timeout per exchange)
2. A **volume-weighted median** is computed across available sources
3. Standard deviation across sources is calculated and logged as a health signal
4. Aggregated price is stored in Redis with a 5-minute TTL

