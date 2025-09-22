package entity

import ()

// SystemStats represents system statistics
type SystemStats struct {
	BaseEntity
	CPUUsage      float64 `json:"cpu_usage" db:"cpu_usage"`
	MemoryUsage   float64 `json:"memory_usage" db:"memory_usage"`
	DiskUsage     float64 `json:"disk_usage" db:"disk_usage"`
	DiskTotal     int64   `json:"disk_total" db:"disk_total"`
	DiskUsed      int64   `json:"disk_used" db:"disk_used"`
	DiskAvailable int64   `json:"disk_available" db:"disk_available"`
	NetworkIn     int64   `json:"network_in" db:"network_in"`
	NetworkOut    int64   `json:"network_out" db:"network_out"`
	Uptime        int64   `json:"uptime" db:"uptime"`
	LoadAverage1  float64 `json:"load_average_1" db:"load_average_1"`
	LoadAverage5  float64 `json:"load_average_5" db:"load_average_5"`
	LoadAverage15 float64 `json:"load_average_15" db:"load_average_15"`
}
