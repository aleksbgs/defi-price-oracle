package main

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/username/defi-price-oracle/internal/oracle"
	pb "github.com/username/defi-price-oracle/proto"
)

type grpcHandler struct {
	pb.UnimplementedOracleServiceServer
	oracle *oracle.Oracle
	logger *slog.Logger
}

func newGRPCHandler(orc *oracle.Oracle, logger *slog.Logger) *grpcHandler {
	return &grpcHandler{oracle: orc, logger: logger}
}

// GetPrice returns the latest cached price for a trading pair.
func (h *grpcHandler) GetPrice(ctx context.Context, req *pb.GetPriceRequest) (*pb.GetPriceResponse, error) {
	if req.Pair == "" {
		return nil, status.Error(codes.InvalidArgument, "pair is required")
	}

	ap, err := h.oracle.GetCachedPrice(ctx, req.Pair)
	if err != nil {
		h.logger.Warn("get price cache miss", "pair", req.Pair, "err", err)
		return nil, status.Errorf(codes.NotFound, "no price data for pair %s", req.Pair)
	}

	return &pb.GetPriceResponse{
		Pair:      ap.Pair,
		Price:     ap.Price,
		Sources:   int32(ap.Sources),
		Deviation: ap.Deviation,
	}, nil
}
