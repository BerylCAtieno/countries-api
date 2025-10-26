package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BerylCAtieno/countries/handlers"
	"github.com/BerylCAtieno/countries/models"
	"github.com/BerylCAtieno/countries/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// db is the global GORM instance
var db *gorm.DB

func initDB() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found. Proceeding with system environment variables.")
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("FATAL: DB_DSN environment variable is not set.")
	}

	// Initialize GORM connection
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("FATAL: Failed to connect to MySQL: %v", err)
	}

	// Run Migrations
	fmt.Println("Running database migrations...")
	if err := db.AutoMigrate(&models.Country{}); err != nil {
		log.Fatalf("FATAL: Failed to run AutoMigrate: %v", err)
	}
	fmt.Println("Database setup complete.")
}

func main() {
	initDB()

	// Get PORT from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := gin.Default()

	// Initialize handlers with the DB connection
	h := handlers.NewHandler(db)

	// Setup routes with versioning
	routes.SetupRoutes(r, h)

	fmt.Printf("🌍 API Server running on :%s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
