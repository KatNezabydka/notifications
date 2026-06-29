// Command sync advances the status of every user's notifications one step
// (unread -> read -> archived -> unread). It walks the users table in batches
// of --batch-size ids (keyset pagination) and rotates each batch's
// notifications with a single UPDATE, bounding the rows touched per statement.
//
// With --dry-run it only reports how many notifications would change (and the
// projected status breakdown) without writing anything.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/joho/godotenv"

	"notifications-api/internal/db"
	"notifications-api/internal/db/sqlc"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	dryRun := flag.Bool("dry-run", false, "report what would change without writing")
	batchSize := flag.Int("batch-size", 2000, "number of user ids processed per batch")
	flag.Parse()

	if *batchSize <= 0 {
		return fmt.Errorf("batch-size must be positive, got %d", *batchSize)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable")

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	q := sqlc.New(pool)

	var (
		afterID    int64
		totalUsers int
		totalRows  int64
		current    = map[string]int64{} // dry-run: pre-rotation status counts
	)
	start := time.Now()

	for {
		ids, err := q.ListUserIDsAfter(ctx, sqlc.ListUserIDsAfterParams{
			AfterID:  afterID,
			RowLimit: clampInt32(*batchSize),
		})
		if err != nil {
			return fmt.Errorf("list user ids after %d: %w", afterID, err)
		}
		if len(ids) == 0 {
			break
		}

		if *dryRun {
			counts, err := q.CountNotificationStatusesForUsers(ctx, ids)
			if err != nil {
				return fmt.Errorf("count statuses for batch ending %d: %w", ids[len(ids)-1], err)
			}
			for _, c := range counts {
				current[c.Status] += c.Count
				totalRows += c.Count
			}
		} else {
			rotated, err := q.RotateNotificationStatuses(ctx, ids)
			if err != nil {
				return fmt.Errorf("rotate statuses for batch ending %d: %w", ids[len(ids)-1], err)
			}
			totalRows += rotated
		}

		totalUsers += len(ids)
		afterID = ids[len(ids)-1]
	}

	took := time.Since(start).Round(time.Millisecond)
	if *dryRun {
		log.Printf("[dry-run] %d users, %d notifications would be rotated (%s)", totalUsers, totalRows, took)
		log.Printf("[dry-run] current:   unread=%d read=%d archived=%d",
			current["unread"], current["read"], current["archived"])
		// After rotation: new unread <- archived, new read <- unread, new archived <- read.
		log.Printf("[dry-run] projected: unread=%d read=%d archived=%d",
			current["archived"], current["unread"], current["read"])
		return nil
	}

	log.Printf("sync complete: %d users, %d notifications rotated in %s", totalUsers, totalRows, took)
	return nil
}

// clampInt32 keeps the batch size within the int32 range pgx expects.
func clampInt32(v int) int32 {
	switch {
	case v < 0:
		return 0
	case v > math.MaxInt32:
		return math.MaxInt32
	default:
		return int32(v)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
