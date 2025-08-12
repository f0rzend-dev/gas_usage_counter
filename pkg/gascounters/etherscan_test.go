package gascounters_test

import (
	"encoding/json"
	"gas_usage_counter/pkg/gascounters"
	"gas_usage_counter/pkg/scanners"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEtherscan_GasUsed_Success(t *testing.T) {
	t.Parallel()

	// Arrange
	const (
		address = "DoesNotMetter"
		apiKey  = "DoesNotMetter"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("startBlock") == "42" {
			w.WriteHeader(http.StatusOK)
			err := json.NewEncoder(w).Encode(scanners.Response{
				Status:  "1",
				Message: "OK",
				Result:  []byte("[]"),
			})
			require.NoError(t, err)
		}
		result, err := json.Marshal([]scanners.Transaction{
			{
				Hash:        "0x0",
				From:        address,
				To:          "other",
				BlockNumber: decimal.NewFromInt(42),
				GasUsed:     decimal.NewFromInt(21),
			},
			{
				Hash:        "0x1",
				From:        address,
				To:          "other",
				BlockNumber: decimal.NewFromInt(42),
				GasUsed:     decimal.NewFromInt(21),
			},
			{
				Hash:        "0x2",
				From:        "other",
				To:          address,
				BlockNumber: decimal.NewFromInt(42),
				GasUsed:     decimal.NewFromInt(21),
			},
		})
		require.NoError(t, err)

		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(scanners.Response{
			Status:  "1",
			Message: "OK",
			Result:  result,
		})
	}))
	t.Cleanup(server.Close)

	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	api := scanners.NewEtherscan(u, server.Client(), apiKey, 0)

	sut := gascounters.NewEtherscan(api)
	expectedCount := decimal.NewFromInt(42)

	// Act
	actual, err := sut.GasUsed(t.Context(), address)

	// Assert
	require.NoError(t, err)
	assert.Truef(t, expectedCount.Equal(actual), "got %s but %s expected", actual, expectedCount)
}

func TestEtherscan_GasUsed_Error(t *testing.T) {
	t.Parallel()

	// Arrange
	const (
		address = "DoesNotMetter"
		apiKey  = "DoesNotMetter"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	api := scanners.NewEtherscan(u, server.Client(), apiKey, 0)

	sut := gascounters.NewEtherscan(api)

	// Act
	actual, err := sut.GasUsed(t.Context(), address)

	// Assert
	require.Error(t, err)
	assert.True(t, decimal.Zero.Equal(actual))
}
