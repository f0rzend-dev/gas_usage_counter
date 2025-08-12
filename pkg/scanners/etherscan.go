package scanners

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"time"

	"github.com/shopspring/decimal"
)

const (
	EtherscanEthereumEndpoint    = "https://api.etherscan.io/v2/api?chainid=1"
	EtherscanOptimismEndpoint    = "https://api.etherscan.io/v2/api?chainid=10"
	EtherscanBaseEndpoint        = "https://api.etherscan.io/v2/api?chainid=8453"
	EtherscanArbitrumOneEndpoint = "https://api.etherscan.io/v2/api?chainid=42161"
	EtherscanPolygonEndpoint     = "https://api.etherscan.io/v2/api?chainid=137"
)

const (
	FreeTierRPS   = 5
	FreeTierDelay = time.Second / FreeTierRPS
)

type Etherscan struct {
	baseURL *url.URL
	client  *http.Client
	delay   time.Duration
}

func NewEtherscan(baseURL *url.URL, client *http.Client, apiKey string, delay time.Duration) *Etherscan {
	query := baseURL.Query()
	query.Set("apikey", apiKey)

	baseURL.RawQuery = query.Encode()

	return &Etherscan{
		baseURL: baseURL,
		client:  client,
		delay:   delay,
	}
}

const MessageNoTransactions = "No transactions found"

func (es *Etherscan) NormalTransactions(ctx context.Context, address string) iter.Seq2[Transaction, error] {
	query := es.baseURL.Query()
	return func(yield func(Transaction, error) bool) {
		query.Set("module", "account")
		query.Set("action", "txlist")
		query.Set("address", address)
		query.Set("startBlock", "0")
		query.Set("endBlock", "latest")

		startBlock := "0"
		for {
			query.Set(
				"startBlock",
				startBlock,
			)
			u := es.baseURL.ResolveReference(&url.URL{RawQuery: query.Encode()})

			txs, err := es.processRequest(ctx, u.String())
			if err != nil {
				yield(Transaction{}, err)
				return
			}

			for _, tx := range txs {
				if ctx.Err() != nil {
					return
				}

				if !yield(tx, nil) {
					return
				}
			}

			if len(txs) < 10_000 {
				return
			}

			startBlock = txs[len(txs)-1].BlockNumber.Sub(decimal.NewFromInt(1)).String()
			time.Sleep(es.delay)
		}
	}
}

func (es *Etherscan) processRequest(ctx context.Context, url string) ([]Transaction, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}

	resp, err := es.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("read error response body: %w", err)
		}

		return nil, fmt.Errorf("unexpected status code: %d; body: %s", resp.StatusCode, body)
	}

	var response Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, fmt.Errorf("decode http response: %w", err)
	}

	// TODO: i dont think that identifying error by response.message is a good idea.
	// TODO: but this error is returned with status 0, as any other (i think).
	if response.Status != "1" && response.Message != MessageNoTransactions {
		return nil, response
	}

	txs := make([]Transaction, 0)
	err = json.Unmarshal(response.Result, &txs)
	if err != nil {
		return nil, fmt.Errorf("unmarshaling result: %s", err)
	}

	return txs, nil
}

type Response struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

func (r Response) Error() string {
	return fmt.Sprintf("%s - %s: %s", r.Status, r.Message, r.Result)
}

type Transaction struct {
	Hash        string          `json:"hash"`
	From        string          `json:"from"`
	To          string          `json:"to"`
	BlockNumber decimal.Decimal `json:"blockNumber"`
	GasUsed     decimal.Decimal `json:"gasUsed"`
	IsError     string          `json:"isError"`
}
