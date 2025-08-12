package main

import (
	"context"
	"fmt"
	"gas_usage_counter/pkg/gascounters"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: KEY=<key> gas_usage_counter <address>")
		return
	}

	address := os.Args[1]
	apiKey := os.Getenv("KEY")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	client := http.DefaultClient

	log.Printf("Address: %s\n", address)

	var wg *sync.WaitGroup = &sync.WaitGroup{}

	for source, factory := range map[string]gascounters.Factory{
		"blockscout": gascounters.NewBlockscoutFactory(client),
		"etherscan":  gascounters.NewEtherscanFactory(apiKey, client),
		"multiple": gascounters.NewMultipleFactory([]gascounters.Factory{
			gascounters.NewBlockscoutFactory(client),
			gascounters.NewEtherscanFactory(apiKey, client),
		}),
	} {
		for blockchain, key := range map[string]gascounters.BlockchainKey{
			"arbitrum": gascounters.BlockchainKeyArbitrum,
			"base":     gascounters.BlockchainKeyBase,
			"ethereum": gascounters.BlockchainKeyEthereum,
			"optimism": gascounters.BlockchainKeyOptimism,
			"polygon":  gascounters.BlockchainKeyPolygon,
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()

				counter, err := factory.NewGasCounter(key)
				if err != nil {
					log.Printf("Error creating counter for %s (%s): %v", blockchain, source, err)
					return
				}

				gasUsed, err := counter.GasUsed(ctx, address)
				if err != nil {
					log.Printf("Error getting gas usage for %s (%s): %v", blockchain, source, err)
					return
				}

				log.Printf("%s (%s): %s", blockchain, source, gasUsed.String())
			}()
		}
	}

	wg.Wait()
}
