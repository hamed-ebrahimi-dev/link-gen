package database

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Paginate provides pagination functionality
type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
	Pages    int   `json:"pages"`
}

// Paginate applies pagination to a GORM query
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}

		if pageSize <= 0 {
			pageSize = 10
		}

		if pageSize > 100 {
			pageSize = 100
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

// GetPaginationInfo calculates pagination information
func GetPaginationInfo(db *gorm.DB, page, pageSize int, total int64) *Pagination {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	pages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Pages:    pages,
	}
}

// WithTransaction executes a function within a database transaction
func WithTransaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return DB.WithContext(ctx).Transaction(fn)
}

// BulkInsert performs bulk insert operation
func BulkInsert(ctx context.Context, data interface{}, batchSize int) error {
	if batchSize <= 0 {
		batchSize = 1000
	}

	return DB.WithContext(ctx).CreateInBatches(data, batchSize).Error
}

// TableExists checks if a table exists in the database
func TableExists(tableName string) bool {
	return DB.Migrator().HasTable(tableName)
}

// ColumnExists checks if a column exists in a table
func ColumnExists(tableName, columnName string) bool {
	return DB.Migrator().HasColumn(tableName, columnName)
}

// CreateIndex creates an index on specified columns
func CreateIndex(tableName, indexName string, columns ...string) error {
	query := fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)",
		indexName, tableName, joinColumns(columns))
	return DB.Exec(query).Error
}

// DropIndex drops an index
func DropIndex(indexName string) error {
	query := fmt.Sprintf("DROP INDEX IF EXISTS %s", indexName)
	return DB.Exec(query).Error
}

// joinColumns joins column names with commas
func joinColumns(columns []string) string {
	if len(columns) == 0 {
		return ""
	}

	result := columns[0]
	for i := 1; i < len(columns); i++ {
		result += ", " + columns[i]
	}
	return result
}

// GetDatabaseSize returns the size of the database in bytes
func GetDatabaseSize() (int64, error) {
	var size int64
	err := DB.Raw("SELECT pg_database_size(current_database())").Scan(&size).Error
	return size, err
}

// GetTableSize returns the size of a specific table in bytes
func GetTableSize(tableName string) (int64, error) {
	var size int64
	query := "SELECT pg_total_relation_size(?)"
	err := DB.Raw(query, tableName).Scan(&size).Error
	return size, err
}
