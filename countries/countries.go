package countries

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/BerylCAtieno/countries/models"
)

type apiCountryResponse struct {
	Name        string            `json:"name"`
	Capital     string            `json:"capital"`
	Region      string            `json:"region"`
	Population  int               `json:"population"`
	Currencies  []models.Currency `json:"currencies"`
	Flag        string            `json:"flag"`
	Independent bool              `json:"independent"`
}

func FetchCountries() ([]models.CountryResponsePayload, error) {
	url := "https://restcountries.com/v2/all?fields=name,capital,region,population,flag,currencies"

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)

	if err != nil {
		return nil, fmt.Errorf("error fetching countries data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}

	var apiData []apiCountryResponse

	if err := json.NewDecoder(resp.Body).Decode(&apiData); err != nil {
		return nil, fmt.Errorf("error decoding JSON: %w", err)
	}

	var countries []models.CountryResponsePayload

	for _, c := range apiData {

		countries = append(countries, models.CountryResponsePayload{
			Name:        c.Name,
			Capital:     c.Capital,
			Region:      c.Region,
			Population:  c.Population,
			Currencies:  c.Currencies,
			Flag:        c.Flag,
			Independent: c.Independent,
		})
	}

	return countries, nil

}
