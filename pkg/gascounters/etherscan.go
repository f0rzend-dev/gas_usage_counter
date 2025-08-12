package gascounters

import (
	"context"
	"fmt"
	"gas_usage_counter/pkg/scanners"
	"github.com/shopspring/decimal"
	"strings"
)

type Etherscan struct {
	api *scanners.Etherscan
}

func NewEtherscan(api *scanners.Etherscan) *Etherscan {
	return &Etherscan{api: api}
}

func (es *Etherscan) GasUsed(ctx context.Context, address string) (decimal.Decimal, error) {
	totalGas := decimal.New(0, 0)
	for tx, err := range es.api.NormalTransactions(ctx, address) {
		if err != nil {
			return decimal.Zero, fmt.Errorf("iter transactions: %w", err)
		}

		if strings.ToLower(tx.From) != strings.ToLower(address) {
			continue
		}

		if tx.IsError == "1" {
			continue
		}

		totalGas = totalGas.Add(tx.GasUsed)
	}

	return totalGas, nil
}
