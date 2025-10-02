package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/blocky/basm-go-sdk/basm"
)

type PriceResponse struct {
	Data map[string]struct {
		Quote map[string]struct {
			Price float64 `json:"price"`
		} `json:"quote"`
	} `json:"data"`
}

type VerificationResult struct {
	CollateralOK bool    `json:"collateral_ok"`
	CurrentPrice float64 `json:"current_price"`
	Error        string  `json:"error,omitempty"`
}

type Args struct {
	Collateral string `json:"collateral"` // in BTC
	Loan       string `json:"loan"`       // in USD
}

type SecretArgs struct {
	CMCAPIKey string `json:"CMC_API_KEY"`
}

//export verifyLoanAgainstCollateral
func verifyLoanAgainstCollateral(inputPtr uint64, secretPtr uint64) uint64 {
	// Parse input JSON from host
	var args Args
	inputData := basm.ReadFromHost(inputPtr)
	if err := json.Unmarshal(inputData, &args); err != nil {
		return WriteError(fmt.Errorf("could not unmarshal input args: %w", err))
	}

	// Parse secret input
	var secrets SecretArgs
	secretData := basm.ReadFromHost(secretPtr)
	if len(secretData) > 0 && string(secretData) != "{}" {
	    if err := json.Unmarshal(secretData, &secrets); err != nil {
	        return WriteError(fmt.Errorf("could not unmarshal secret args: %w", err))
	    }
	}

	collateral, err := strconv.ParseFloat(args.Collateral, 64)
	if err != nil {
		return WriteError(fmt.Errorf("invalid collateral: %w", err))
	}

	loan, err := strconv.ParseFloat(args.Loan, 64)
	if err != nil {
		return WriteError(fmt.Errorf("invalid loan: %w", err))
	}

	// Secure API request with secret
	resp, err := basm.HTTPRequest(basm.HTTPRequestInput{
		Method: "GET",
		URL:    "https://pro-api.coinmarketcap.com/v1/cryptocurrency/quotes/latest?symbol=BTC&convert=USD",
		Headers: map[string][]string{
			"X-CMC_PRO_API_KEY": {secrets.CMCAPIKey},
			"Accept": {"application/json"},
		},
	})

	if err != nil {
		return WriteError(fmt.Errorf("failed to fetch BTC price: %w", resp))
	}

	if resp.StatusCode != 200 {
	    return WriteError(fmt.Errorf("CoinMarketCap returned %d: %s", resp.StatusCode, string(resp.Body)))
	}

	var cmcResp PriceResponse

	if err := json.Unmarshal(resp.Body, &cmcResp); err != nil {
		return WriteError(fmt.Errorf("failed to parse CMC response: %w", err))
	}

	price := cmcResp.Data["BTC"].Quote["USD"].Price
	collateralOK := collateral*price >= loan

	result := VerificationResult{
		CollateralOK: collateralOK,
		CurrentPrice: price,
	}

	return WriteOutput(result)
}

func main() {}
