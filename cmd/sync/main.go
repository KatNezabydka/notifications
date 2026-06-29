// Command sync advances the status of every user's notifications one step
// (unread -> read -> archived -> unread).
//
// A single producer walks the users table in batches of --batch-size ids
// (keyset pagination) and feeds them to --workers goroutines that rotate each
// batch concurrently. Batches are disjoint by user_id, so no notification is
// touched twice and the per-batch UPDATEs never lock the same rows.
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
	"sync/atomic"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/sync/errgroup"

	"notifications-api/internal/db"
	"notifications-api/internal/db/sqlc"
)

// counters aggregate work across the concurrent workers.
type counters struct {
	users    atomic.Int64
	rows     atomic.Int64
	unread   atomic.Int64 // dry-run only
	read     atomic.Int64 // dry-run only
	archived atomic.Int64 // dry-run only
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	dryRun := flag.Bool("dry-run", false, "report what would change without writing")
	batchSize := flag.Int("batch-size", 2000, "number of user ids processed per batch")
	workers := flag.Int("workers", 8, "number of concurrent workers (keep <= DB pool size)")
	flag.Parse()

	if *batchSize <= 0 {
		return fmt.Errorf("batch-size must be positive, got %d", *batchSize)
	}
	if *workers <= 0 {
		return fmt.Errorf("workers must be positive, got %d", *workers)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable")

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	// *sqlc.Queries wraps the pool, which is safe for concurrent use, so a single
	// instance is shared across all workers.
	q := sqlc.New(pool)
	var c counters
	start := time.Now()

	g, ctx := errgroup.WithContext(ctx)
	batches := make(chan []int64, *workers)

	// Producer: enumerate user ids and feed batches to the workers.
	g.Go(func() error {
		defer close(batches)
		var afterID int64
		for {
			ids, err := q.ListUserIDsAfter(ctx, sqlc.ListUserIDsAfterParams{
				AfterID:  afterID,
				RowLimit: clampInt32(*batchSize),
			})
			if err != nil {
				return fmt.Errorf("list user ids after %d: %w", afterID, err)
			}
			if len(ids) == 0 {
				return nil
			}
			afterID = ids[len(ids)-1]
			select {
			case batches <- ids:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	})

	// Workers: rotate (or, in dry-run, count) each batch.
	for range *workers {
		g.Go(func() error {
			for ids := range batches {
				if *dryRun {
					if err := c.count(ctx, q, ids); err != nil {
						return err
					}
				} else {
					rotated, err := q.RotateNotificationStatuses(ctx, ids)
					if err != nil {
						return fmt.Errorf("rotate statuses for batch ending %d: %w", ids[len(ids)-1], err)
					}
					c.rows.Add(rotated)
				}
				c.users.Add(int64(len(ids)))
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	took := time.Since(start).Round(time.Millisecond)
	if *dryRun {
		log.Printf("[dry-run] %d users, %d notifications would be rotated (%s, %d workers)",
			c.users.Load(), c.rows.Load(), took, *workers)
		log.Printf("[dry-run] current:   unread=%d read=%d archived=%d",
			c.unread.Load(), c.read.Load(), c.archived.Load())
		// After rotation: new unread <- archived, new read <- unread, new archived <- read.
		log.Printf("[dry-run] projected: unread=%d read=%d archived=%d",
			c.archived.Load(), c.unread.Load(), c.read.Load())
		return nil
	}

	log.Printf("sync complete: %d users, %d notifications rotated in %s (%d workers)",
		c.users.Load(), c.rows.Load(), took, *workers)
	return nil
}

// count tallies the current per-status totals for a batch (dry-run path).
func (c *counters) count(ctx context.Context, q *sqlc.Queries, ids []int64) error {
	rows, err := q.CountNotificationStatusesForUsers(ctx, ids)
	if err != nil {
		return fmt.Errorf("count statuses for batch ending %d: %w", ids[len(ids)-1], err)
	}
	for _, r := range rows {
		switch r.Status {
		case "unread":
			c.unread.Add(r.Count)
		case "read":
			c.read.Add(r.Count)
		case "archived":
			c.archived.Add(r.Count)
		}
		c.rows.Add(r.Count)
	}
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
