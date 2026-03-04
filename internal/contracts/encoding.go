package contracts

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// priceOracleABI is the minimal ABI for the updatePrice function.
const priceOracleABI = `[
  {
    "inputs": [
      {"internalType": "string",  "name": "pair",  "type": "string"},
      {"internalType": "uint256", "name": "price", "type": "uint256"}
    ],
    "name": "updatePrice",
    "outputs": [],
    "stateMutability": "nonpayable",
    "type": "function"
  }
]`

var parsedABI abi.ABI

func init() {
	var err error
	parsedABI, err = abi.JSON(strings.NewReader(priceOracleABI))
	if err != nil {
		panic(fmt.Sprintf("contracts: invalid ABI: %v", err))
	}
}

func encodeUpdatePrice(pair string, price *big.Int) ([]byte, error) {
	return parsedABI.Pack("updatePrice", pair, price)
}

func sendRawTransaction(
	ctx context.Context,
	client *ethclient.Client,
	auth *bind.TransactOpts,
	to common.Address,
	data []byte,
) (*types.Transaction, error) {
	tx := types.NewTransaction(
		auth.Nonce.Uint64(),
		to,
		big.NewInt(0),
		auth.GasLimit,
		auth.GasPrice,
		data,
	)

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("get chain id: %w", err)
	}

	signer := types.NewLondonSigner(chainID)
	signedTx, err := auth.Signer(auth.From, tx)
	if err != nil {
		// Fallback: sign manually
		signedTx, err = types.SignTx(tx, signer, nil)
		if err != nil {
			return nil, fmt.Errorf("sign transaction: %w", err)
		}
	}

	if err := client.SendTransaction(ctx, signedTx); err != nil {
		return nil, fmt.Errorf("send transaction: %w", err)
	}
	return signedTx, nil
}
