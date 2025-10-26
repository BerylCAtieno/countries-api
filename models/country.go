package models

import "time"

type Country struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"size:255;not null" json:"name"`
	NameLower       string    `gorm:"size:255;not null;uniqueIndex" json:"-"`
	Capital         *string   `gorm:"size:255" json:"capital,omitempty"`
	Region          *string   `gorm:"size:100" json:"region,omitempty"`
	Population      int64     `gorm:"not null" json:"population"`
	CurrencyCode    *string   `gorm:"size:10" json:"currency_code,omitempty"`
	ExchangeRate    *float64  `json:"exchange_rate,omitempty"`
	EstimatedGDP    *float64  `json:"estimated_gdp,omitempty"`
	FlagURL         *string   `gorm:"type:text" json:"flag_url,omitempty"`
	LastRefreshedAt time.Time `gorm:"not null" json:"last_refreshed_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
