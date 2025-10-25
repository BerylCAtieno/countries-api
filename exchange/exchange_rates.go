package exchange

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type apiExchangeRatesResponse struct {
	Result             string             `json:"result"`
	Provider           string             `json:"provider"`
	Documentation      string             `json:"documentation"`
	TermsOfUse         string             `json:"terms_of_use"`
	TimeLastUpdateUnix int64              `json:"time_last_update_unix"`
	TimeLastUpdateUTC  string             `json:"time_last_update_utc"`
	TimeNextUpdateUnix int64              `json:"time_next_update_unix"`
	TimeNextUpdateUTC  string             `json:"time_next_update_utc"`
	TimeEolUnix        int64              `json:"time_eol_unix"`
	BaseCode           string             `json:"base_code"`
	Rates              map[string]float64 `json:"rates"`
}

func FetchExchangeRates(base string) (*apiExchangeRatesResponse, error) {
	url := fmt.Sprintf("https://open.er-api.com/v6/latest/%s", base)

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)

	if err != nil {
		return nil, fmt.Errorf("error fetching exchange rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}

	var exchangeRateData apiExchangeRatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&exchangeRateData); err != nil {
		return nil, fmt.Errorf("error decoding JSON: %w", err)
	}

	return &exchangeRateData, nil
}
