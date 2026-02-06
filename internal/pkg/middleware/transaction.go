package middleware

import (
	"short_link/internal/database"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// TransactionMiddleware provides database transaction support
func TransactionMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Start a new transaction
		tx := database.DB.Begin()
		if tx.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to start transaction")
		}

		// Store transaction in context
		c.Locals("tx", tx)

		// Continue to next handler
		err := c.Next()

		if err != nil {
			// Rollback on error
			tx.Rollback()
			return err
		}

		// Check if response status indicates error
		if c.Response().StatusCode() >= 400 {
			tx.Rollback()
		} else {
			// Commit transaction
			if commitErr := tx.Commit().Error; commitErr != nil {
				tx.Rollback()
				return fiber.NewError(fiber.StatusInternalServerError, "Failed to commit transaction")
			}
		}

		return nil
	}
}

// GetTx retrieves transaction from fiber context
func GetTx(c fiber.Ctx) *gorm.DB {
	if tx, ok := c.Locals("tx").(*gorm.DB); ok {
		return tx
	}
	return database.DB
}
