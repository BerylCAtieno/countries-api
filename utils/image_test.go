package utils_test

import (
	"fmt"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/BerylCAtieno/countries/models"
	"github.com/BerylCAtieno/countries/utils"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NOTE: Replace this with your actual test database DSN (e.g., from a test config or ENV)
const TestDSN = "beryl:My%40Pass123@tcp(localhost:3306)/countries_db?parseTime=true"

func setupTestDB(t *testing.T) *gorm.DB {
	// Attempt to connect to MySQL test database
	db, err := gorm.Open(mysql.Open(TestDSN), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to MySQL test database at DSN: %s. Error: %v", TestDSN, err)
	}

	// Drop and re-create the table for a clean slate
	db.Migrator().DropTable(&models.Country{})
	db.AutoMigrate(&models.Country{})

	return db
}

func insertMockData(db *gorm.DB, count int) int64 {
	now := time.Now().UTC()
	for i := 1; i <= count; i++ {
		// Ensure GDP is stored correctly. Lower GDP for smaller index (i=1 has lowest GDP)
		gdp := float64(i) * 1000000000.0

		region := "Asia"
		currency := "USD"
		exchangeRate := 1.0
		flagURL := "http://example.com/flag.svg"
		db.Create(&models.Country{
			Name:            fmt.Sprintf("Country %d", i),
			NameLower:       fmt.Sprintf("country %d", i),
			Region:          &region,
			Population:      int64(10000000 * i),
			CurrencyCode:    &currency,
			ExchangeRate:    &exchangeRate,
			EstimatedGDP:    &gdp,
			FlagURL:         &flagURL,
			LastRefreshedAt: now,
		})
	}
	// Verify that the highest GDP (Country 7) is in the database
	var result models.Country
	db.Order("estimated_gdp DESC").First(&result)
	fmt.Printf("Mock data inserted. Highest GDP is %s\n", result.Name)
	return int64(count)
}

func TestGenerateSummaryImage_MySQL(t *testing.T) {
	// 1. Setup DB and Insert Data
	db := setupTestDB(t)
	totalCount := insertMockData(db, 7) // Insert 7 countries to verify Top 5 sorting
	refreshTime := time.Now().UTC()

	// 2. Define expected file path and clean it up before and after the test
	// Note: We use utils.ImagePath which is "cache/summary.png" from your utils package
	imagePath := utils.ImagePath
	os.Remove(imagePath)

	// 3. Call the function under test
	err := utils.GenerateSummaryImage(db, totalCount, refreshTime)

	// 4. Assertions

	// Assert 4a: No error during generation
	assert.NoError(t, err, "GenerateSummaryImage should not return an error")

	// Assert 4b: File exists
	_, err = os.Stat(imagePath)
	assert.NoError(t, err, "Generated image file should exist at %s", imagePath)

	// Assert 4c: File is a valid PNG image (Confirms image library worked)
	file, err := os.Open(imagePath)
	assert.NoError(t, err, "Should be able to open the generated image file")

	_, err = png.Decode(file)
	file.Close()
	assert.NoError(t, err, "The generated file should be a valid PNG image")

	// 5. Clean up the generated file and the mock data
	os.Remove(imagePath)
	db.Migrator().DropTable(&models.Country{})
}
