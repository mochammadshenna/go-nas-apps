package entity

import (
	"fmt"
	"time"
)

// BaseEntity provides common fields for all entities
type BaseEntity struct {
	ID        string    `json:"id" db:"id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy string    `json:"created_by" db:"created_by"`
	UpdatedBy string    `json:"updated_by" db:"updated_by"`
}

// BeforeCreate sets default values before entity creation
func (e *BaseEntity) BeforeCreate(userID string) {
	e.ID = generateID()
	e.CreatedAt = time.Now()
	e.UpdatedAt = time.Now()
	e.CreatedBy = userID
	e.UpdatedBy = userID
}

// BeforeUpdate sets default values before entity update
func (e *BaseEntity) BeforeUpdate(userID string) {
	e.UpdatedAt = time.Now()
	e.UpdatedBy = userID
}

// Helper function to generate ID (using UUID)
func generateID() string {
	// In real implementation, use github.com/google/uuid
	return fmt.Sprintf("id_%d", time.Now().UnixNano())
}
