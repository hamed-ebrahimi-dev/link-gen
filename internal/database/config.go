package database

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseConfig holds all database configuration
type DatabaseConfig struct {
	// Connection settings
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	TimeZone string

	// Pool settings
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  time.Duration

	// GORM settings
	LogLevel                                 logger.LogLevel
	DisableForeignKeyConstraintWhenMigrating bool
	SkipDefaultTransaction                   bool
	PrepareStmt                              bool
	CreateBatchSize                          int
}

// GetDefaultConfig returns default database configuration
func GetDefaultConfig() *DatabaseConfig {
	return &DatabaseConfig{
		Host:                                     "localhost",
		Port:                                     "5432",
		User:                                     "postgres",
		Password:                                 "",
		DBName:                                   "postgres",
		SSLMode:                                  "disable",
		TimeZone:                                 "UTC",
		MaxOpenConns:                             25,
		MaxIdleConns:                             5,
		MaxLifetime:                              time.Hour,
		LogLevel:                                 logger.Info,
		DisableForeignKeyConstraintWhenMigrating: false,
		SkipDefaultTransaction:                   false,
		PrepareStmt:                              true,
		CreateBatchSize:                          1000,
	}
}

// ToGormConfig converts DatabaseConfig to gorm.Config
func (c *DatabaseConfig) ToGormConfig() *gorm.Config {
	return &gorm.Config{
		Logger:                                   logger.Default.LogMode(c.LogLevel),
		DisableForeignKeyConstraintWhenMigrating: c.DisableForeignKeyConstraintWhenMigrating,
		SkipDefaultTransaction:                   c.SkipDefaultTransaction,
		PrepareStmt:                              c.PrepareStmt,
		CreateBatchSize:                          c.CreateBatchSize,
	}
}

// GetDSN returns the database connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode, c.TimeZone,
	)
}
