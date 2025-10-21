package models

import (
	"time"
)

// LeadStatus represents the status of a lead (e.g., New, Contacted, Won).
type LeadStatus struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	ColorHex  string    `gorm:"size:7" json:"color_hex"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
