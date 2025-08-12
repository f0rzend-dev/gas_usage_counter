package gascounters

import (
	"context"
	"gas_usage_counter/pkg/scanners"
	"github.com/shopspring/decimal"
)

type Blockscout struct {
	api *scanners.Blockscout
}

func NewBlockscout(api *scanners.Blockscout) *Blockscout {
	return &Blockscout{api: api}
}

func (bs *Blockscout) GasUsed(ctx context.Context, address string) (decimal.Decimal, error) {
	counters, err := bs.api.Counters(ctx, address)
	if err != nil {
		return decimal.Decimal{}, err
	}

	return counters.GasUsage, nil
}
