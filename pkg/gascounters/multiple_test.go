package gascounters_test

import (
	"context"
	"errors"
	"gas_usage_counter/pkg/gascounters"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMultiple(t *testing.T) {
	t.Parallel()

	expected := decimal.NewFromInt(42)

	failable := &GasCounterMock{
		GasUsedFunc: func(ctx context.Context, address string) (decimal.Decimal, error) {
			t.Logf("called failable function")
			return decimal.Zero, errors.New("some unexpected error")
		},
	}

	successful := &GasCounterMock{
		GasUsedFunc: func(ctx context.Context, address string) (decimal.Decimal, error) {
			t.Logf("called successful function")
			return expected, nil
		},
	}

	multiple := gascounters.NewMultiple([]gascounters.GasCounter{
		failable,
		successful,
	})

	result, err := multiple.GasUsed(t.Context(), "DoesNotMetter")
	assert.NoError(t, err)
	assert.Equal(t, expected, result)

	assert.Len(t, failable.GasUsedCalls(), 1)
	assert.Len(t, successful.GasUsedCalls(), 1)
}
