package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/BerylCAtieno/countries/models"
	"github.com/BerylCAtieno/countries/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// The Handler struct holds the database connection
type Handler struct {
	DB *gorm.DB
}

// NewHandler creates a new handler instance
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{DB: db}
}

// --- Helper Functions ---

// ErrorResponse struct for consistent JSON error replies
type ErrorResponse struct {
	Error   string      `json:"error"`
	Details interface{} `json:"details,omitempty"`
}

func sendError(c *gin.Context, status int, err string, details interface{}) {
	c.JSON(status, ErrorResponse{Error: err, Details: details})
}

// --- API Endpoints ---

// RefreshCountries handles POST /countries/refresh
func (h *Handler) RefreshCountries(c *gin.Context) {
	// Call the service to refresh countries. Handle external API errors specifically.
	if err := services.RefreshCountries(h.DB); err != nil {
		if serviceErr, ok := err.(*services.ExternalAPIError); ok {
			sendError(c, http.StatusServiceUnavailable, "External data source unavailable", fmt.Sprintf("Could not fetch data from %s", serviceErr.Source))
			return
		}

		sendError(c, http.StatusInternalServerError, "Internal server error", "Failed to complete country refresh process.")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Country data refreshed successfully"})
}

// GetCountries handles GET /countries (with filters and sorting)
func (h *Handler) GetCountries(c *gin.Context) {
	// Read query parameters
	region := c.Query("region")
	currency := c.Query("currency")
	sort := c.Query("sort")

	query := h.DB.Model(&models.Country{})

	if region != "" {
		query = query.Where("region = ?", region)
	}
	if currency != "" {
		query = query.Where("currency_code = ?", currency)
	}

	if sort == "gdp_desc" {
		query = query.Order("estimated_gdp DESC")
	} else if sort == "gdp_asc" {
		query = query.Order("estimated_gdp ASC")
	}

	var countries []models.Country
	if err := query.Find(&countries).Error; err != nil {
		sendError(c, http.StatusInternalServerError, "Internal server error", "Failed to retrieve countries.")
		return
	}

	c.JSON(http.StatusOK, countries)
}

// GetCountryByName handles GET /countries/:name
func (h *Handler) GetCountryByName(c *gin.Context) {
	name := c.Param("name")
	var country models.Country

	// Match by name_lower (case-insensitive search requirement)
	if err := h.DB.Where("name_lower = ?", name).First(&country).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			sendError(c, http.StatusNotFound, "Country not found", nil)
			return
		}
		sendError(c, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	c.JSON(http.StatusOK, country)
}

// DeleteCountry handles DELETE /countries/:name
func (h *Handler) DeleteCountry(c *gin.Context) {
	name := c.Param("name")

	// Perform deletion by name_lower
	result := h.DB.Where("name_lower = ?", name).Delete(&models.Country{})

	if result.Error != nil {
		sendError(c, http.StatusInternalServerError, "Internal server error", "Failed to delete country.")
		return
	}

	if result.RowsAffected == 0 {
		sendError(c, http.StatusNotFound, "Country not found", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Country '%s' deleted successfully", name)})
}

// GetStatus handles GET /status
func (h *Handler) GetStatus(c *gin.Context) {
	// 1. Get total count
	var totalCountries int64
	h.DB.Model(&models.Country{}).Count(&totalCountries)

	// 2. Get the last refresh timestamp from the most recently updated record
	var country models.Country
	h.DB.Order("last_refreshed_at DESC").Limit(1).Select("last_refreshed_at").Find(&country)

	// Handle case where DB is empty
	lastRefreshedAt := country.LastRefreshedAt.Format(time.RFC3339)
	if totalCountries == 0 {
		lastRefreshedAt = "N/A"
	}

	c.JSON(http.StatusOK, gin.H{
		"total_countries":   totalCountries,
		"last_refreshed_at": lastRefreshedAt,
	})
}

// GetSummaryImage handles GET /countries/image
func (h *Handler) GetSummaryImage(c *gin.Context) {
	// Define the image path
	imagePath := "./cache/summary.png"

	// Check if the file exists
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		sendError(c, http.StatusNotFound, "Summary image not found", nil)
		return
	}

	// Serve the file
	c.File(imagePath)
}
