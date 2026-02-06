package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"short_link/internal/database"
	"short_link/internal/module/router"

	"github.com/gofiber/fiber/v3"
)

func main() {
	// Initialize database connection
	database.ConnectPostgres()

	// Run database migrations
	if err := database.AutoMigrate(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize Fiber app with configuration
	app := fiber.New(fiber.Config{
		AppName:      "Short Link API",
		ServerHeader: "Fiber",
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Register routes
	router.RegisterRouter(app)

	// Health check endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// Database health check endpoint
	app.Get("/health/db", func(c fiber.Ctx) error {
		health := database.CheckHealth()
		if health.Status == "healthy" {
			return c.JSON(health)
		}
		return c.Status(fiber.StatusServiceUnavailable).JSON(health)
	})

	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"hello": "world"})
	})

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Gracefully shutting down...")
		_ = app.Shutdown()

		// Close database connection
		if err := database.CloseDB(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	log.Println("🚀 Server starting on :3000")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
