package models

import "time"

// User represents an application user for authentication and RBAC.
type User struct {
    ID           uint      `gorm:"primaryKey" json:"id"`
    Username     string    `gorm:"size:100;uniqueIndex;not null" json:"username"`
    PasswordHash string    `gorm:"size:255;not null" json:"-"`
    Role         string    `gorm:"size:50;not null" json:"role"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
