package utils

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"github.com/BerylCAtieno/countries/models"
	"github.com/fogleman/gg"
	"gorm.io/gorm"
)

// consts for image dimensions and file path
const (
	ImageWidth  = 600
	ImageHeight = 400
	ImagePath   = "cache/summary.png"
	FontPath    = "fonts/Roboto-VariableFont_wdth,wght.ttf"
)

// GenerateSummaryImage queries the DB, creates a summary image, and saves it to disk.
func GenerateSummaryImage(db *gorm.DB, totalCountries int64, lastRefreshedAt time.Time) error {
	// Fetch Top 5 Countries by Estimated GDP
	var topCountries []models.Country

	result := db.Order("estimated_gdp DESC").Limit(5).Find(&topCountries)
	if result.Error != nil {
		return fmt.Errorf("failed to fetch top countries for image: %w", result.Error)
	}

	// Setup Drawing Context
	dc := gg.NewContext(ImageWidth, ImageHeight)

	// Set background color (light gray)
	dc.SetColor(color.RGBA{R: 240, G: 240, B: 240, A: 255})
	dc.Clear()

	// Add a title bar (dark blue)
	dc.SetColor(color.RGBA{R: 50, G: 70, B: 100, A: 255})
	dc.DrawRectangle(0, 0, ImageWidth, 50)
	dc.Fill()

	// Load Font and Set Text Properties
	if err := dc.LoadFontFace(FontPath, 20); err != nil {
		// Fallback to basic drawing if font fails, but log the warning
		fmt.Printf("Warning: Failed to load font: %v. Using default drawing.\n", err)
	}

	// Draw Header Text
	dc.SetColor(color.White)
	dc.DrawString("Country Data API Summary", ImageWidth/2, 30)
	dc.Fill()

	// Draw Main Content
	dc.SetColor(color.Black)
	dc.LoadFontFace(FontPath, 16)

	// Draw Total Countries
	y := 80.0
	dc.DrawString(fmt.Sprintf("Total Countries: %d", totalCountries), 20, y)
	y += 30

	// Draw Last Refreshed At
	dc.DrawString(fmt.Sprintf("Last Refreshed: %s (UTC)", lastRefreshedAt.Format(time.RFC822)), 20, y)
	y += 50

	// Draw Top 5 List Title
	dc.LoadFontFace(FontPath, 18)
	dc.DrawString("Top 5 Countries by Estimated GDP:", 20, y)
	y += 30
	dc.LoadFontFace(FontPath, 14)

	// Draw Top 5 List
	for i, country := range topCountries {
		// Safely handle nil pointers for EstimatedGDP and CurrencyCode
		var gdpStr string
		if country.EstimatedGDP != nil {
			gdpStr = fmt.Sprintf("%.2f", *country.EstimatedGDP)
		} else {
			gdpStr = "N/A"
		}

		currency := "N/A"
		if country.CurrencyCode != nil {
			currency = *country.CurrencyCode
		}

		line := fmt.Sprintf("%d. %s - GDP: $%s (%s)", i+1, country.Name, gdpStr, currency)
		dc.DrawString(line, 40, y)
		y += 20
	}

	// Save the Image
	// Ensure the 'cache' directory exists
	if err := os.MkdirAll(filepath.Dir(ImagePath), 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Save the final PNG file
	if err := dc.SavePNG(ImagePath); err != nil {
		return fmt.Errorf("failed to save summary image: %w", err)
	}

	fmt.Printf("Summary image successfully generated and saved to %s\n", ImagePath)
	return nil
}
