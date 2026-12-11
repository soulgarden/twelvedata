// Package main demonstrates how to retrieve ETF data using the Twelve Data API.
package main

import (
	"fmt"
	"log"

	"github.com/rs/zerolog"
	"github.com/soulgarden/twelvedata"
	"github.com/soulgarden/twelvedata/request"
	"github.com/valyala/fasthttp"
)

func runETFExample() {
	logger := zerolog.New(nil).Level(zerolog.Disabled)

	cfg := &twelvedata.Conf{
		APIKey: "demo",
	}

	httpCli := twelvedata.NewHTTPCli(&fasthttp.Client{}, cfg, &logger)
	client := twelvedata.NewClient(httpCli, cfg)

	etfData, credits, err := client.GetETFSummary(request.GetETFSummary{
		APIKey: request.APIKey{
			APIKey: cfg.APIKey,
		},
		Symbol: "VTI",
	})

	if err != nil {
		log.Printf("Error getting ETF data: %v", err)
		return
	}

	fmt.Printf("Successfully retrieved ETF data\n")
	fmt.Printf("Credits used: %d, remaining: %d\n",
		credits.GetCreditsUsed(), credits.GetCreditsLeft())

	fmt.Printf("  - Symbol: %s\n", etfData.ETF.Summary.Symbol)
	fmt.Printf("  - Name: %s\n", etfData.ETF.Summary.Name)
	fmt.Printf("  - Fund Family: %s\n", etfData.ETF.Summary.FundFamily)
	fmt.Printf("  - Currency: %s\n", etfData.ETF.Summary.Currency)
	if etfData.ETF.Summary.NetAssets.Valid {
		fmt.Printf("  - Net Assets: $%.2fB\n", float64(etfData.ETF.Summary.NetAssets.Int64)/1e9)
	}
	if etfData.ETF.Summary.ExpenseRatioNet.Valid {
		fmt.Printf("  - Expense Ratio: %.3f%%\n", etfData.ETF.Summary.ExpenseRatioNet.Float64*100)
	}
}

func main() { runETFExample() }
