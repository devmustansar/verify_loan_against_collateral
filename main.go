package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/blocky/basm-go-sdk/basm"
)

// PriceResponse models the JSON response structure returned by the
// CoinMarketCap API for cryptocurrency price lookups.
type PriceResponse struct {
	Data map[string]struct {
		Quote map[string]struct {
			Price float64 `json:"price"`
		} `json:"quote"`
	} `json:"data"`
}

// VerificationResult represents the attested output returned to the user.
// It indicates whether the collateral is sufficient, the BTC price used,
// and any error message if something went wrong.
type VerificationResult struct {
	CollateralOK bool    `json:"collateral_ok"`
	CurrentPrice float64 `json:"current_price"`
	Error        string  `json:"error,omitempty"`
}

// Args contains the public input values supplied by the user.
// These are part of the attested function call and safe to include in proofs.
type Args struct {
	Collateral string `json:"collateral"` // amount of BTC pledged
	Loan       string `json:"loan"`       // requested loan amount in USD
}

// SecretArgs contains private input values (secrets) such as API keys.
// These are handled securely inside the enclave and never exposed.
type SecretArgs struct {
	CMCAPIKey string `json:"CMC_API_KEY"`
}

// verifyLoanAgainstCollateral is the main exported WASM function.
// It validates whether the provided BTC collateral is enough to cover
// the requested USD loan by fetching real-time BTC price data from CoinMarketCap.
//
// The flow is:
// 1. Parse inputs (collateral, loan).
// 2. Parse secrets (CoinMarketCap API key).
// 3. Fetch BTC price securely inside enclave.
// 4. Compute whether collateral * price >= loan.
// 5. Return structured attested JSON output.
//
//export verifyLoanAgainstCollateral
func verifyLoanAgainstCollateral(inputPtr uint64, secretPtr uint64) uint64 {
	//  Parse input arguments 
	var args Args
	inputData := basm.ReadFromHost(inputPtr)
	if err := json.Unmarshal(inputData, &args); err != nil {
		return WriteError(fmt.Errorf("could not unmarshal input args: %w", err))
	}

	//  Parse secret arguments (API key) 
	var secrets SecretArgs
	secretData := basm.ReadFromHost(secretPtr)
	if len(secretData) > 0 && string(secretData) != "{}" {
		if err := json.Unmarshal(secretData, &secrets); err != nil {
			return WriteError(fmt.Errorf("could not unmarshal secret args: %w", err))
		}
	}

	//  Convert input values to numeric types 
	collateral, err := strconv.ParseFloat(args.Collateral, 64)
	if err != nil {
		return WriteError(fmt.Errorf("invalid collateral: %w", err))
	}
	loan, err := strconv.ParseFloat(args.Loan, 64)
	if err != nil {
		return WriteError(fmt.Errorf("invalid loan: %w", err))
	}

	//  Make secure HTTPS request to CoinMarketCap API 
	resp, err := basm.HTTPRequest(basm.HTTPRequestInput{
		Method: "GET",
		URL:    "https://pro-api.coinmarketcap.com/v1/cryptocurrency/quotes/latest?symbol=BTC&convert=USD",
		Headers: map[string][]string{
			"X-CMC_PRO_API_KEY": {secrets.CMCAPIKey}, // provided securely
			"Accept":            {"application/json"},
		},
	})
	if err != nil {
		return WriteError(fmt.Errorf("failed to fetch BTC price: %w", err))
	}
	if resp.StatusCode != 200 {
		return WriteError(fmt.Errorf("CoinMarketCap returned %d: %s", resp.StatusCode, string(resp.Body)))
	}

	//  Parse CoinMarketCap response 
	var cmcResp PriceResponse
	if err := json.Unmarshal(resp.Body, &cmcResp); err != nil {
		return WriteError(fmt.Errorf("failed to parse CMC response: %w", err))
	}

	//  Compute collateral sufficiency 
	price := cmcResp.Data["BTC"].Quote["USD"].Price
	collateralOK := collateral*price >= loan

	//  Return structured attested output 
	result := VerificationResult{
		CollateralOK: collateralOK,
		CurrentPrice: price,
	}
	return WriteOutput(result)
}

// main is empty because the actual entry point is the exported WASM function.
func main() {}
