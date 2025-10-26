package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/BerylCAtieno/countries/countries"
	"github.com/BerylCAtieno/countries/exchange"
	"github.com/BerylCAtieno/countries/models"
	"github.com/BerylCAtieno/countries/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func RefreshCountries(db *gorm.DB) error {
	// Fetch country and exchange rate data
	apiCountries, err := countries.FetchCountries()
	if err != nil {
		return fmt.Errorf("failed to fetch countries: %w", err)
	}

	rates, err := exchange.FetchExchangeRates("USD")
	if err != nil {
		return fmt.Errorf("failed to fetch exchange rates: %w", err)
	}

	// Begin DB transaction
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	now := time.Now().UTC()
	formattedTime := now.Format(time.RFC3339)

	// Loop through each country and upsert
	for _, ac := range apiCountries {
		var currencyCode *string
		var exchangeRate *float64

		if len(ac.Currencies) > 0 && ac.Currencies[0].Code != "" {
			code := strings.ToUpper(ac.Currencies[0].Code)
			currencyCode = &code

			if rate, ok := rates.Rates[code]; ok {
				exchangeRate = &rate
			}
		}

		// Calculate estimated GDP
		estGDP := utils.CalculateEstimatedGDP(ac.Population, exchangeRate)

		country := models.Country{
			Name:            ac.Name,
			NameLower:       strings.ToLower(ac.Name),
			Capital:         &ac.Capital,
			Region:          &ac.Region,
			Population:      int64(ac.Population),
			CurrencyCode:    currencyCode,
			ExchangeRate:    exchangeRate,
			EstimatedGDP:    estGDP,
			FlagURL:         &ac.Flag,
			LastRefreshedAt: now,
		}

		// Upsert record (update on name_lower conflict)
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "name_lower"}},
			UpdateAll: true,
		}).Create(&country).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to upsert %s: %w", ac.Name, err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Image generation logic
	var totalCountries int64
	if err := db.Model(&models.Country{}).Count(&totalCountries).Error; err != nil {
		fmt.Printf("Warning: Failed to get total country count for image: %v\n", err)
		totalCountries = 0
	}

	if err := utils.GenerateSummaryImage(db, totalCountries, formattedTime); err != nil {
		fmt.Printf("Warning: Could not generate summary image: %v\n", err)
	}

	fmt.Println("Countries data refreshed successfully.")
	return nil
}
