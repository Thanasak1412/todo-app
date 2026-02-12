package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"todo-app/internal/config"
	"todo-app/internal/delivery/http"
	"todo-app/internal/repository"
	"todo-app/internal/usecase"
)

func main() {
	// Load .env file if it exists (for local development)
	// On Railway, env vars are injected directly, so this is optional
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Load database configuration from environment variables
	dbConfig := config.LoadDatabaseConfig()
	log.Printf("Connecting to PostgreSQL at %s:%s/%s", dbConfig.Host, dbConfig.Port, dbConfig.DBName)

	// Initialize database connection pool
	pool, err := config.NewDatabasePool(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to PostgreSQL successfully")

	// Initialize layers (Dependency Injection)
	// Repository Layer - PostgreSQL
	todoRepo := repository.NewPostgresRepository(pool)

	// Use Case Layer
	todoUseCase := usecase.NewTodoUseCase(todoRepo)

	// Delivery Layer (HTTP)
	router := http.NewRouter(todoUseCase)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)

	// Graceful shutdown
	go func() {
		if err := router.Run(":" + port); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	pool.Close()
	log.Println("Server stopped")
}
