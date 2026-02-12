package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"todo-app/internal/config"
	"todo-app/internal/domain"
)

func main() {
	// Parse command line flags
	migrateData := flag.Bool("data", false, "Migrate data from JSON file to PostgreSQL")
	jsonPath := flag.String("json", "", "Path to JSON data file (required if -data is set)")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Load database configuration
	cfg := config.LoadDatabaseConfig()
	log.Printf("Connecting to database at %s:%s/%s", cfg.Host, cfg.Port, cfg.DBName)

	// Connect to database
	pool, err := config.NewDatabasePool(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to database successfully")

	// Run schema migration
	if err := runSchemaMigration(ctx, pool); err != nil {
		log.Fatalf("Schema migration failed: %v", err)
	}

	// Migrate data if requested
	if *migrateData {
		if *jsonPath == "" {
			// Default to data/todos.json
			execDir, _ := os.Getwd()
			*jsonPath = filepath.Join(execDir, "data", "todos.json")
		}

		if err := migrateDataFromJSON(ctx, pool, *jsonPath); err != nil {
			log.Fatalf("Data migration failed: %v", err)
		}
	}

	log.Println("Migration completed successfully!")
}

func runSchemaMigration(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Running schema migration...")

	schema := `
		CREATE TABLE IF NOT EXISTS todos (
			title VARCHAR(255) NOT NULL,
			id VARCHAR(36) PRIMARY KEY,
			description TEXT DEFAULT '',
			completed BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			deleted BOOLEAN NOT NULL DEFAULT FALSE
		);

		ALTER TABLE todos
		ADD COLUMN IF NOT EXISTS deleted BOOLEAN NOT NULL DEFAULT FALSE;

		CREATE INDEX IF NOT EXISTS idx_todos_created_at ON todos(created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_todos_completed ON todos(completed);
		CREATE INDEX IF NOT EXISTS idx_todos_deleted ON todos(deleted);
	`

	_, err := pool.Exec(ctx, schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	log.Println("Schema migration completed")
	return nil
}

func migrateDataFromJSON(ctx context.Context, pool *pgxpool.Pool, jsonPath string) error {
	log.Printf("Migrating data from %s...", jsonPath)

	// Read JSON file
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("failed to read JSON file: %w", err)
	}

	var todos []domain.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	log.Printf("Found %d todos to migrate", len(todos))

	// Insert each todo
	inserted := 0
	skipped := 0

	for _, todo := range todos {
		// Check if todo already exists
		var exists bool
		err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM todos WHERE id = $1)", todo.ID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check existing todo: %w", err)
		}

		if exists {
			log.Printf("Skipping existing todo: %s", todo.ID)
			skipped++
			continue
		}

		// Insert todo
		_, err = pool.Exec(ctx, `
			INSERT INTO todos (id, title, description, completed, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, todo.ID, todo.Title, todo.Description, todo.Completed, todo.CreatedAt, todo.UpdatedAt)

		if err != nil {
			return fmt.Errorf("failed to insert todo %s: %w", todo.ID, err)
		}

		log.Printf("Inserted todo: %s - %s", todo.ID, todo.Title)
		inserted++
	}

	log.Printf("Data migration completed: %d inserted, %d skipped", inserted, skipped)
	return nil
}
