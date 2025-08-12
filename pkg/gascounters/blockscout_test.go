package gascounters_test

import (
	"encoding/json"
	"gas_usage_counter/pkg/gascounters"
	"gas_usage_counter/pkg/scanners"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestBlockscout_GasUsed_Success(t *testing.T) {
	t.Parallel()

	// Arrange
	const address = "DoesNotMetter"
	expectedCount := decimal.NewFromFloat(42)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := json.NewEncoder(w).Encode(scanners.Counters{
			GasUsage: expectedCount,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)

	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	api := scanners.NewBlockscout(u, server.Client())

	sut := gascounters.NewBlockscout(api)

	// Act
	actual, err := sut.GasUsed(t.Context(), address)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expectedCount, actual)
}

func TestBlockscout_GasUsed_Error(t *testing.T) {
	t.Parallel()

	// Arrange
	const address = "DoesNotMetter"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	api := scanners.NewBlockscout(u, server.Client())

	sut := gascounters.NewBlockscout(api)

	// Act
	actual, err := sut.GasUsed(t.Context(), address)

	// Assert
	require.Error(t, err)
	assert.True(t, decimal.Zero.Equal(actual))
}
