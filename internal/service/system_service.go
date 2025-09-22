package service

import (
	"context"
	"fmt"
	"time"

	"go-nas-apps/internal/entity"
	"go-nas-apps/internal/repository"
	"go-nas-apps/internal/util/cache"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemService interface defines system service operations
type SystemService interface {
	GetCurrentStats(ctx context.Context) (*entity.SystemStats, error)
	GetStatsHistory(ctx context.Context, limit int) ([]*entity.SystemStats, error)
}

// systemService implements SystemService
type systemService struct {
	systemRepo repository.SystemRepository
	cache      cache.RedisCache
}

// NewSystemService creates a new system service
func NewSystemService(systemRepo repository.SystemRepository, cache cache.RedisCache) SystemService {
	return &systemService{
		systemRepo: systemRepo,
		cache:      cache,
	}
}

// GetCurrentStats gets current system statistics
func (s *systemService) GetCurrentStats(ctx context.Context) (*entity.SystemStats, error) {
	// Check cache first
	cacheKey := "system:stats:current"
	var stats entity.SystemStats
	err := s.cache.Get(ctx, cacheKey, &stats)

	if err == nil {
		return &stats, nil
	}

	// Collect system stats
	stats = entity.SystemStats{}
	stats.BeforeCreate("system")

	// CPU usage
	if cpuPercent, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercent) > 0 {
		stats.CPUUsage = cpuPercent[0]
	}

	// Memory usage
	if memInfo, err := mem.VirtualMemory(); err == nil {
		stats.MemoryUsage = memInfo.UsedPercent
	}

	// Disk usage
	if diskInfo, err := disk.Usage("/"); err == nil {
		stats.DiskUsage = diskInfo.UsedPercent
		stats.DiskTotal = int64(diskInfo.Total)
		stats.DiskUsed = int64(diskInfo.Used)
		stats.DiskAvailable = int64(diskInfo.Free)
	}

	// Network stats
	if netInfo, err := net.IOCounters(false); err == nil && len(netInfo) > 0 {
		stats.NetworkIn = int64(netInfo[0].BytesRecv)
		stats.NetworkOut = int64(netInfo[0].BytesSent)
	}

	// Load average
	if loadInfo, err := load.Avg(); err == nil {
		stats.LoadAverage1 = loadInfo.Load1
		stats.LoadAverage5 = loadInfo.Load5
		stats.LoadAverage15 = loadInfo.Load15
	}

	// Uptime (simplified)
	stats.Uptime = time.Now().Unix() // In real app, use proper uptime calculation

	// Save to database
	if err := s.systemRepo.CreateStats(ctx, &stats); err != nil {
		// Log error but don't fail
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, &stats, 5*time.Minute); err != nil {
		// Log error but don't fail
	}

	return &stats, nil
}

// GetStatsHistory gets system statistics history
func (s *systemService) GetStatsHistory(ctx context.Context, limit int) ([]*entity.SystemStats, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("system:stats:history:%d", limit)
	var stats []*entity.SystemStats
	err := s.cache.Get(ctx, cacheKey, &stats)

	if err == nil {
		return stats, nil
	}

	// Get from database
	stats, err = s.systemRepo.ListStats(ctx, limit)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if err := s.cache.Set(ctx, cacheKey, stats, 10*time.Minute); err != nil {
		// Log error but don't fail
	}

	return stats, nil
}
