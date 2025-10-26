package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BerylCAtieno/countries/models"
	"github.com/BerylCAtieno/countries/services"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NOTE: You must have a .env file or environment variable set for DB_DSN
func main() {
	// Load environment variables (assuming you use a .env file)
	if err := godotenv.Load(); err != nil {
		// Log but don't fail if .env isn't strictly required (e.g., if ENV vars are set directly)
		log.Println("No .env file found. Proceeding with system environment variables.")
	}

	// 1. Get the Database DSN from environment variables
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("FATAL: DB_DSN environment variable is not set. Cannot connect to MySQL.")
	}

	// IMPORTANT: It's best practice to use a separate test database DSN here
	// If your main DSN is always set to the production/dev database, modify this
	// to use a dedicated TEST_DB_DSN. For this example, we use DB_DSN.
	fmt.Printf("Attempting to connect to database: [%s]...\n", dsn)

	// 2. Initialize GORM connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("FATAL: Failed to connect to MySQL: %v", err)
	}

	// 3. Run Migrations
	fmt.Println("Running database migrations...")
	err = db.AutoMigrate(&models.Country{})
	if err != nil {
		log.Fatalf("FATAL: Failed to run AutoMigrate: %v", err)
	}
	fmt.Println("Database setup complete.")

	// 4. Execute the Service Function
	fmt.Println("Starting service refresh and image generation...")
	if err := services.RefreshCountries(db); err != nil {
		log.Fatalf("FATAL: RefreshCountries failed: %v", err)
	}

	// 5. Success and Verification Steps
	fmt.Println("\n==============================================")
	fmt.Println("✅ Refresh and Image Generation Test Successful!")
	fmt.Println("==============================================")
	fmt.Println("Next steps for manual verification:")
	fmt.Println("1. Check your database to ensure country records were updated.")
	fmt.Println("2. Check the disk for the generated image:")
	fmt.Printf("   -> Look for: %s\n", "cache/summary.png")
	fmt.Println("3. Open the image file to visually verify the count, GDP list, and timestamp.")
}
