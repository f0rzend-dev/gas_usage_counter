package scanners

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/shopspring/decimal"
)

// https://docs.blockscout.com/devs/replace-links
const (
	BlockscoutEthereumEndpoint = "https://eth.blockscout.com/api/v2"
	BlockscoutOptimismEndpoint = "https://optimism.blockscout.com/api/v2"
	BlockscoutBaseEndpoint     = "https://base.blockscout.com/api/v2"
	BlockscoutArbitrumEndpoint = "https://arbitrum.blockscout.com/api/v2"
	BlockscoutPolygonEndpoint  = "https://polygon.blockscout.com/api/v2"
)

type Blockscout struct {
	// https://eth.blockscout.com/api-docs

	baseURL *url.URL
	client  *http.Client
}

func NewBlockscout(baseURL *url.URL, client *http.Client) *Blockscout {
	return &Blockscout{
		baseURL: baseURL,
		client:  client,
	}
}

func (b *Blockscout) Counters(ctx context.Context, address string) (Counters, error) {
	u := b.baseURL.JoinPath("addresses", address, "counters")

	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return Counters{}, err
	}

	resp, err := b.client.Do(req)
	if err != nil {
		return Counters{}, fmt.Errorf("send request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return Counters{}, fmt.Errorf("read error response body: %w", err)
		}

		return Counters{}, fmt.Errorf("unexpected status code: %d; body: %s", resp.StatusCode, body)
	}

	var counters Counters
	err = json.NewDecoder(resp.Body).Decode(&counters)
	if err != nil {
		return Counters{}, fmt.Errorf("decode response: %w", err)
	}

	return counters, nil
}

type Counters struct {
	GasUsage decimal.Decimal `json:"gas_usage_count"`
}
