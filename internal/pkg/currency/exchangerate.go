package currency

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ExchangeRateResponse represents the response from v6.exchangerate-api.com
type ExchangeRateResponse struct {
	Result          string             `json:"result"`
	Documentation   string             `json:"documentation"`
	TermsOfUse      string             `json:"terms_of_use"`
	TimeLastUpdate  int64              `json:"time_last_update_unix"`
	BaseCode        string             `json:"base_code"`
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

// GetRates fetches the latest conversion rates for IDR as base currency.
func GetRates(apiKey string) (*ExchangeRateResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("exchange rate api key is missing")
	}

	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/IDR", apiKey)
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch exchange rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exchange rate api returned status: %d", resp.StatusCode)
	}

	var result ExchangeRateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode exchange rate response: %w", err)
	}

	return &result, nil
}
