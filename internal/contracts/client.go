package contracts

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// OracleClient handles interaction with the on-chain PriceOracle contract.
type OracleClient struct {
	client          *ethclient.Client
	contractAddress common.Address
	privateKey      *ecdsa.PrivateKey
	chainID         *big.Int
}

// NewOracleClient creates a new Ethereum client bound to the PriceOracle contract.
func NewOracleClient(rpcURL, privateKeyHex, contractAddress string) (*OracleClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial ethereum node: %w", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("get chain id: %w", err)
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	return &OracleClient{
		client:          client,
		contractAddress: common.HexToAddress(contractAddress),
		privateKey:      privateKey,
		chainID:         chainID,
	}, nil
}

// SubmitPrice encodes the price as an integer (price * 1e8) and sends it to the contract.
func (c *OracleClient) SubmitPrice(ctx context.Context, pair string, price float64) error {
	auth, err := c.buildTransactOpts(ctx)
	if err != nil {
		return fmt.Errorf("build tx opts: %w", err)
	}

	// Convert float price to uint256 with 8 decimal places (Chainlink convention).
	priceInt := new(big.Int).SetInt64(int64(price * 1e8))

	// In production you would use a generated Go binding from abigen.
	// Here we call the contract directly using the ABI-encoded calldata.
	calldata, err := encodeUpdatePrice(pair, priceInt)
	if err != nil {
		return fmt.Errorf("encode calldata: %w", err)
	}

	tx, err := sendRawTransaction(ctx, c.client, auth, c.contractAddress, calldata)
	if err != nil {
		return fmt.Errorf("send transaction: %w", err)
	}

	receipt, err := bind.WaitMined(ctx, c.client, tx)
	if err != nil {
		return fmt.Errorf("wait for mining: %w", err)
	}
	if receipt.Status == 0 {
		return fmt.Errorf("transaction reverted: %s", tx.Hash().Hex())
	}

	return nil
}

func (c *OracleClient) buildTransactOpts(ctx context.Context) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(c.privateKey, c.chainID)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx

	nonce, err := c.client.PendingNonceAt(ctx, auth.From)
	if err != nil {
		return nil, fmt.Errorf("get nonce: %w", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("suggest gas price: %w", err)
	}
	auth.GasPrice = gasPrice
	auth.GasLimit = 100_000

	return auth, nil
}
