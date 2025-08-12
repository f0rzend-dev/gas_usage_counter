package gascounters

import (
	"context"
	"errors"
	"fmt"
	"github.com/shopspring/decimal"
)

// Multiple gas counter contains list of counters.
// It retrieves values one by one in case of failure until it receives a value from someone or
// until there are no more counters left.
//
// I expect thet you will use it to get data from faster counter (blockscout) first and
// from slower next when fastest is unavailable
type Multiple struct {
	counters []GasCounter
}

func NewMultiple(counters []GasCounter) *Multiple {
	return &Multiple{
		counters: counters,
	}
}

var ErrCannotGetGasUsed = errors.New("cannot get gas used")

func (m *Multiple) GasUsed(ctx context.Context, address string) (decimal.Decimal, error) {
	errs := make([]error, 0)
	for _, counter := range m.counters {
		gasUsed, err := counter.GasUsed(ctx, address)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		return gasUsed, nil
	}

	return decimal.Zero, fmt.Errorf("%w: %s", ErrCannotGetGasUsed, ErrCannotGetGasUsed)
}
