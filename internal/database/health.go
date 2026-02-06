package database

import (
	"context"
	"fmt"
	"time"
)

// HealthCheck checks database connectivity and returns status
type HealthStatus struct {
	Status      string        `json:"status"`
	Message     string        `json:"message"`
	Latency     time.Duration `json:"latency"`
	Connections struct {
		Open    int `json:"open"`
		Idle    int `json:"idle"`
		InUse   int `json:"in_use"`
		MaxOpen int `json:"max_open"`
		MaxIdle int `json:"max_idle"`
	} `json:"connections"`
}

// CheckHealth performs a comprehensive health check on the database
func CheckHealth() *HealthStatus {
	status := &HealthStatus{
		Status:  "unhealthy",
		Message: "Database connection not initialized",
	}

	if DB == nil {
		return status
	}

	sqlDB, err := DB.DB()
	if err != nil {
		status.Message = fmt.Sprintf("Failed to get underlying sql.DB: %v", err)
		return status
	}

	// Test connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	err = sqlDB.PingContext(ctx)
	latency := time.Since(start)

	if err != nil {
		status.Message = fmt.Sprintf("Database ping failed: %v", err)
		status.Latency = latency
		return status
	}

	// Get connection pool stats
	stats := sqlDB.Stats()
	status.Connections.Open = stats.OpenConnections
	status.Connections.Idle = stats.Idle
	status.Connections.InUse = stats.InUse
	status.Connections.MaxOpen = stats.MaxOpenConnections
	// MaxIdleConnections is not available in sql.DBStats, so we'll skip it

	status.Status = "healthy"
	status.Message = "Database is accessible"
	status.Latency = latency

	return status
}

// IsHealthy returns true if database is healthy
func IsHealthy() bool {
	health := CheckHealth()
	return health.Status == "healthy"
}
