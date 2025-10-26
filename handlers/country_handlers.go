package handlers

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/BerylCAtieno/countries/models"
// 	"github.com/BerylCAtieno/countries/services"
// 	"github.com/BerylCAtieno/countries/utils"
// 	"gorm.io/gorm"
// )

// type APIHandler struct {
// 	db *gorm.DB
// }

// func NewAPIHandler(db *gorm.DB) *APIHandler {
// 	return &APIHandler{db: db}
// }

// func (h *APIHandler) RefreshCountries(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	// Refresh countries data
// 	err := services.RefreshCountries(h.db)
// 	if err != nil {
// 		http.Error(w, `{"error":"External data source unavailable","details":"`+err.Error()+`"}`, http.StatusServiceUnavailable)
// 		return
// 	}

// 	// Get total count for image generation
// 	var totalCount int64
// 	h.db.Model(&models.Country{}).Count(&totalCount)

// 	// Generate summary image
// 	if err := utils.GenerateSummaryImage(h.db, totalCount, time.Now().UTC()); err != nil {
// 		// Log the error but don't fail the request
// 		log.Printf("Failed to generate summary image: %v", err)
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(map[string]string{"message": "Countries data refreshed successfully"})
// }

// func (h *APIHandler) GetCountries(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	query := h.db.Model(&models.Country{})

// 	// Apply filters
// 	if region := r.URL.Query().Get("region"); region != "" {
// 		query = query.Where("region = ?", region)
// 	}
// 	if currency := r.URL.Query().Get("currency"); currency != "" {
// 		query = query.Where("currency_code = ?", currency)
// 	}

// 	// Apply sorting
// 	if sort := r.URL.Query().Get("sort"); sort == "gdp_desc" {
// 		query = query.Order("estimated_gdp DESC")
// 	}

// 	var countries []models.Country
// 	if err := query.Find(&countries).Error; err != nil {
// 		http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(countries)
// }

// func (h *APIHandler) GetCountryByName(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	name := strings.TrimPrefix(r.URL.Path, "/countries/")
// 	var country models.Country

// 	if err := h.db.Where("LOWER(name) = LOWER(?)", name).First(&country).Error; err != nil {
// 		if err == gorm.ErrRecordNotFound {
// 			http.Error(w, `{"error":"Country not found"}`, http.StatusNotFound)
// 			return
// 		}
// 		http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(country)
// }

// func (h *APIHandler) DeleteCountry(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodDelete {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	name := strings.TrimPrefix(r.URL.Path, "/countries/")
// 	result := h.db.Where("LOWER(name) = LOWER(?)", name).Delete(&models.Country{})

// 	if result.Error != nil {
// 		http.Error(w, `{"error":"Internal server error"}`, http.StatusInternalServerError)
// 		return
// 	}

// 	if result.RowsAffected == 0 {
// 		http.Error(w, `{"error":"Country not found"}`, http.StatusNotFound)
// 		return
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(map[string]string{"message": "Country deleted successfully"})
// }

// func (h *APIHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	var totalCountries int64
// 	var lastRefreshed models.Country

// 	h.db.Model(&models.Country{}).Count(&totalCountries)
// 	h.db.Order("last_refreshed_at DESC").Select("last_refreshed_at").First(&lastRefreshed)

// 	status := struct {
// 		TotalCountries  int64     `json:"total_countries"`
// 		LastRefreshedAt time.Time `json:"last_refreshed_at"`
// 	}{
// 		TotalCountries:  totalCountries,
// 		LastRefreshedAt: lastRefreshed.LastRefreshedAt,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(status)
// }

// func (h *APIHandler) GetImage(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
// 		return
// 	}

// 	// Check if image exists
// 	if _, err := os.Stat(utils.ImagePath); os.IsNotExist(err) {
// 		http.Error(w, `{"error":"Summary image not found"}`, http.StatusNotFound)
// 		return
// 	}

// 	// Serve the image
// 	http.ServeFile(w, r, utils.ImagePath)
// }
