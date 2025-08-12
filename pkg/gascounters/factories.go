//go:generate go tool go-enum -f factories.go
package gascounters

import (
	"context"
	"errors"
	"fmt"
	"gas_usage_counter/pkg/scanners"
	"github.com/shopspring/decimal"
	"net/http"
	"net/url"
)

var (
	_ GasCounter = &Blockscout{}
	_ GasCounter = &Etherscan{}
	_ GasCounter = &Multiple{}
)

//go:generate go tool moq -rm -out gas_counter_moq_test.go -pkg gascounters_test . GasCounter
type GasCounter interface {
	GasUsed(ctx context.Context, address string) (decimal.Decimal, error)
}

// BlockchainKey is used by factories
// ENUM(arbitrum, base, ethereum, optimism, polygon)
type BlockchainKey string

type Factory interface {
	NewGasCounter(key BlockchainKey) (GasCounter, error)
}

type EtherscanFactory struct {
	apiKey string
	client *http.Client
}

func NewEtherscanFactory(apiKey string, client *http.Client) *EtherscanFactory {
	return &EtherscanFactory{
		apiKey: apiKey,
		client: client,
	}
}

var etherscanURLs = map[BlockchainKey]string{
	BlockchainKeyArbitrum: scanners.EtherscanArbitrumOneEndpoint,
	BlockchainKeyBase:     scanners.EtherscanBaseEndpoint,
	BlockchainKeyEthereum: scanners.EtherscanEthereumEndpoint,
	BlockchainKeyOptimism: scanners.EtherscanOptimismEndpoint,
	BlockchainKeyPolygon:  scanners.EtherscanPolygonEndpoint,
}

func (f *EtherscanFactory) NewGasCounter(key BlockchainKey) (GasCounter, error) {
	apiURL, ok := etherscanURLs[key]
	if !ok {
		return nil, errors.New("blockchain key not found")
	}

	u, err := url.Parse(apiURL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	api := scanners.NewEtherscan(u, f.client, f.apiKey, scanners.FreeTierDelay)

	return NewEtherscan(api), nil
}

type BlockscoutFactory struct {
	client *http.Client
}

var blockscoutURLs = map[BlockchainKey]string{
	BlockchainKeyArbitrum: scanners.BlockscoutArbitrumEndpoint,
	BlockchainKeyBase:     scanners.BlockscoutBaseEndpoint,
	BlockchainKeyEthereum: scanners.BlockscoutEthereumEndpoint,
	BlockchainKeyOptimism: scanners.BlockscoutOptimismEndpoint,
	BlockchainKeyPolygon:  scanners.BlockscoutPolygonEndpoint,
}

func NewBlockscoutFactory(client *http.Client) *BlockscoutFactory {
	return &BlockscoutFactory{
		client: client,
	}
}

func (f *BlockscoutFactory) NewGasCounter(key BlockchainKey) (GasCounter, error) {
	apiURL, ok := blockscoutURLs[key]
	if !ok {
		return nil, errors.New("blockchain key not found")
	}

	u, err := url.Parse(apiURL)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}

	api := scanners.NewBlockscout(u, f.client)
	return NewBlockscout(api), nil
}

type MultipleFactory struct {
	factories []Factory
}

func NewMultipleFactory(factories []Factory) *MultipleFactory {
	return &MultipleFactory{
		factories: factories,
	}
}

func (f *MultipleFactory) NewGasCounter(key BlockchainKey) (GasCounter, error) {
	counters := make([]GasCounter, 0, len(f.factories))
	for _, factory := range f.factories {
		counter, err := factory.NewGasCounter(key)
		if err != nil {
			return nil, fmt.Errorf("create gas counter: %w", err)
		}

		counters = append(counters, counter)
	}

	return NewMultiple(counters), nil
}
