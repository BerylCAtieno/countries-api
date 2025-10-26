package routes

import (
	"github.com/BerylCAtieno/countries/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, h *handlers.Handler) {
	// API Group with versioning (e.g., /api/v1)
	v1 := r.Group("/api/v1")
	{
		// Status endpoint (no versioning needed, but keeping it inside v1 for consistency)
		v1.GET("/status", h.GetStatus)

		// Countries group
		countries := v1.Group("/countries")
		{
			// POST /countries/refresh -> Fetch and cache data
			countries.POST("/refresh", h.RefreshCountries)

			// GET /countries/image -> Serve summary image
			countries.GET("/image", h.GetSummaryImage)

			// GET /countries -> Get all countries (with filters/sorting)
			countries.GET("", h.GetCountries)

			// GET /countries/:name -> Get one country by name
			countries.GET("/:name", h.GetCountryByName)

			// DELETE /countries/:name -> Delete a country
			countries.DELETE("/:name", h.DeleteCountry)
		}
	}
}
