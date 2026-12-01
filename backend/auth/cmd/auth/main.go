package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"webar.local/backend/auth/postgres"
	"webar.local/backend/auth/redisstore"
	"webar.local/backend/auth/token"
	"webar.local/backend/auth/transport"
	"webar.local/backend/auth/usecase"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 bytes")
	}
	redisURL := os.Getenv("REDIS_URL")
	redisOptions, err := redis.ParseURL(redisURL)
	if err != nil {
		return errors.New("REDIS_URL must be a valid Redis URL")
	}
	secure := true
	if value := os.Getenv("COOKIE_SECURE"); value != "" {
		secure, err = strconv.ParseBool(value)
		if err != nil {
			return errors.New("COOKIE_SECURE must be true or false")
		}
	}
	refreshTTL, err := parseRefreshTTL(os.Getenv("REFRESH_TTL"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return errors.New("DATABASE_URL must be a valid PostgreSQL connection string")
	}
	defer db.Close()
	cache := redis.NewClient(redisOptions)
	defer cache.Close()
	sessions := redisstore.Sessions{Redis: cache, TTL: refreshTTL}
	auth, err := usecase.NewAuth(postgres.Users{DB: db}, sessions, token.JWT{Secret: []byte(jwtSecret)})
	if err != nil {
		return err
	}
	handler := transport.Handler{
		Auth:         auth,
		CookieSecure: secure,
		RefreshTTL:   refreshTTL,
		Ready: func(ctx context.Context) error {
			if err := db.Ping(ctx); err != nil {
				return err
			}
			return cache.Ping(ctx).Err()
		},
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	result := make(chan error, 1)
	go func() {
		log.Printf("auth service listening on %s", addr)
		result <- server.ListenAndServe()
	}()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func parseRefreshTTL(value string) (time.Duration, error) {
	if value == "" {
		return 2 * time.Hour, nil
	}
	ttl, err := time.ParseDuration(value)
	if err != nil || ttl < time.Second || ttl > 24*time.Hour || ttl%time.Second != 0 {
		return 0, errors.New("REFRESH_TTL must be a duration from 1s to 24h in whole seconds")
	}
	return ttl, nil
}
