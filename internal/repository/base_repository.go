package repository

import (
    "context"

    "go-nas-apps/internal/app/database"
)

// BaseRepository interface defines common repository operations
type BaseRepository interface {
	SetSchema(ctx context.Context, q database.Q, schema string)
	GetDB() database.Q
}

// baseRepository implements BaseRepository
type baseRepository struct {
	db database.Q
}

// NewBaseRepository creates a new base repository
func NewBaseRepository(db database.Q) BaseRepository {
	return &baseRepository{db: db}
}

// SetSchema sets the database schema (placeholder implementation)
func (r *baseRepository) SetSchema(ctx context.Context, q database.Q, schema string) {
	// In a real implementation, this would execute SQL to set the schema
	// For now, it's a placeholder
}

// GetDB returns the database connection
func (r *baseRepository) GetDB() database.Q {
	return r.db
}
