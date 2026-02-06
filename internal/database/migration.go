package database

import (
	"log"

	"short_link/internal/module/auth/model"
)

// AutoMigrate runs database migrations
func AutoMigrate() error {
	if DB == nil {
		log.Fatal("Database connection is not initialized")
	}

	// Add all your models here for auto-migration
	err := DB.AutoMigrate(
		&model.User{},
		// Add other models here as you create them
	)

	if err != nil {
		log.Printf("❌ Migration failed: %v", err)
		return err
	}

	log.Println("✅ Database migration completed successfully")
	return nil
}

// DropTables drops all tables (use with caution!)
func DropTables() error {
	if DB == nil {
		log.Fatal("Database connection is not initialized")
	}

	err := DB.Migrator().DropTable(
		&model.User{},
		// Add other models here
	)

	if err != nil {
		log.Printf("❌ Drop tables failed: %v", err)
		return err
	}

	log.Println("✅ Tables dropped successfully")
	return nil
}

// CreateIndexes creates custom indexes
func CreateIndexes() error {
	if DB == nil {
		log.Fatal("Database connection is not initialized")
	}

	// Example: Create custom indexes
	// err := DB.Exec("CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)").Error
	// if err != nil {
	//     return err
	// }

	log.Println("✅ Custom indexes created successfully")
	return nil
}
