package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notifications-api/internal/auth"
	"notifications-api/internal/db"
	"notifications-api/internal/notification"
	"notifications-api/internal/user"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load .env if present; real environment variables still take precedence.
	_ = godotenv.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable")
	addr := getenv("HTTP_ADDR", ":8080")
	jwtSecret := getenv("JWT_SECRET", "dev-secret-change-me")

	if err := db.Migrate(dsn); err != nil {
		return err
	}

	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens := auth.NewTokenManager(jwtSecret, 24*time.Hour)
	userSvc := user.NewService(user.NewRepository(pool), tokens)
	notifSvc := notification.NewService(notification.NewRepository(pool))
	router := newRouter(tokens, userSvc, notifSvc)

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// newRouter wires the HTTP routes: public health and auth endpoints, plus the
// notification CRUD routes behind bearer-token authentication. The user service
// doubles as the auth middleware's Authenticator.
func newRouter(tokens *auth.TokenManager, users *user.Service, notifs *notification.Service) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	user.NewHandler(users).Register(router)

	protected := router.Group("/", auth.RequireUser(tokens, users))
	notification.NewHandler(notifs).Register(protected)

	return router
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
