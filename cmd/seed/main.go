package main

import (
	"context"
	_ "embed"
	"log"
	"os"
	"time"

	"notifications-api/internal/db"

	"github.com/joho/godotenv"
)

//go:embed seed.sql
var seedSQL string

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable")

	if err := db.Migrate(dsn); err != nil {
		return err
	}

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	log.Println("seeding 1,000,001 users and 10,300,000 notifications (this truncates existing data)...")
	start := time.Now()
	if _, err := pool.Exec(ctx, seedSQL); err != nil {
		return err
	}
	log.Printf("seed complete in %s", time.Since(start).Round(time.Millisecond))
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
