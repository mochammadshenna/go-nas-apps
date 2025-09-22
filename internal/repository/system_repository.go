package repository

import (
	"context"

	"go-nas-apps/internal/entity"
    "go-nas-apps/internal/app/database"
	"go-nas-apps/internal/util/exception"
)

// SystemRepository interface defines system repository operations
type SystemRepository interface {
	CreateStats(ctx context.Context, stats *entity.SystemStats) error
	GetLatestStats(ctx context.Context) (*entity.SystemStats, error)
	ListStats(ctx context.Context, limit int) ([]*entity.SystemStats, error)
}

// systemRepository implements SystemRepository
type systemRepository struct {
	BaseRepository
}

// NewSystemRepository creates a new system repository
func NewSystemRepository(db database.Q) SystemRepository {
	return &systemRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// CreateStats creates new system statistics
func (r *systemRepository) CreateStats(ctx context.Context, stats *entity.SystemStats) error {
	query := `
		INSERT INTO system_stats (id, cpu_usage, memory_usage, disk_usage, disk_total, disk_used, disk_available,
		                         network_in, network_out, uptime, load_average_1, load_average_5, load_average_15,
		                         created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	_, err := r.GetDB().ExecContext(ctx, query,
		stats.ID, stats.CPUUsage, stats.MemoryUsage, stats.DiskUsage, stats.DiskTotal,
		stats.DiskUsed, stats.DiskAvailable, stats.NetworkIn, stats.NetworkOut, stats.Uptime,
		stats.LoadAverage1, stats.LoadAverage5, stats.LoadAverage15, stats.CreatedAt, stats.UpdatedAt,
	)

	if err != nil {
		return exception.TranslatePostgresError(ctx, err)
	}

	return nil
}

// GetLatestStats gets the latest system statistics
func (r *systemRepository) GetLatestStats(ctx context.Context) (*entity.SystemStats, error) {
	query := `
		SELECT id, cpu_usage, memory_usage, disk_usage, disk_total, disk_used, disk_available,
		       network_in, network_out, uptime, load_average_1, load_average_5, load_average_15,
		       created_at, updated_at
		FROM system_stats
		ORDER BY created_at DESC
		LIMIT 1
	`

	stats := &entity.SystemStats{}
	err := r.GetDB().QueryRowContext(ctx, query).Scan(
		&stats.ID, &stats.CPUUsage, &stats.MemoryUsage, &stats.DiskUsage, &stats.DiskTotal,
		&stats.DiskUsed, &stats.DiskAvailable, &stats.NetworkIn, &stats.NetworkOut, &stats.Uptime,
		&stats.LoadAverage1, &stats.LoadAverage5, &stats.LoadAverage15, &stats.CreatedAt, &stats.UpdatedAt,
	)

	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}

	return stats, nil
}

// ListStats lists system statistics with limit
func (r *systemRepository) ListStats(ctx context.Context, limit int) ([]*entity.SystemStats, error) {
	query := `
		SELECT id, cpu_usage, memory_usage, disk_usage, disk_total, disk_used, disk_available,
		       network_in, network_out, uptime, load_average_1, load_average_5, load_average_15,
		       created_at, updated_at
		FROM system_stats
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.GetDB().QueryContext(ctx, query, limit)
	if err != nil {
		return nil, exception.TranslatePostgresError(ctx, err)
	}
	defer rows.Close()

	var statsList []*entity.SystemStats
	for rows.Next() {
		stats := &entity.SystemStats{}
		err := rows.Scan(
			&stats.ID, &stats.CPUUsage, &stats.MemoryUsage, &stats.DiskUsage, &stats.DiskTotal,
			&stats.DiskUsed, &stats.DiskAvailable, &stats.NetworkIn, &stats.NetworkOut, &stats.Uptime,
			&stats.LoadAverage1, &stats.LoadAverage5, &stats.LoadAverage15, &stats.CreatedAt, &stats.UpdatedAt,
		)
		if err != nil {
			return nil, exception.TranslatePostgresError(ctx, err)
		}
		statsList = append(statsList, stats)
	}

	return statsList, nil
}
