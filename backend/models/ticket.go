package models

import (
	"time"
)

// Ticket represents the core ticket data model
type Ticket struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Severity    int       `gorm:"not null" json:"severity"` // 0: P0, 1: P1, 2: P2
	Status      int       `gorm:"default:0" json:"status"`  // 0: Pending, 1: Processing, 2: Completed
	Creator     string    `gorm:"not null" json:"creator"`
	Handler     string    `json:"handler"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
