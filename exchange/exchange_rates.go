package exchange

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/BerylCAtieno/countries/models"
)

func FetchExchangeRates(base string) (*models.ExchangeRatesResponse, error) {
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

	var exchangeRateData models.ExchangeRatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&exchangeRateData); err != nil {
		return nil, fmt.Errorf("error decoding JSON: %w", err)
	}

	return &exchangeRateData, nil
}
