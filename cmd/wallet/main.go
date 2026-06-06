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

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"wallet/internal/config"
	"wallet/internal/handler"
	"wallet/internal/repository"
	"wallet/internal/service"
)

func main() {
	if err := godotenv.Load("config.env"); err != nil {
		log.Println("config.env not found, reading process environment instead")
	}

	cfg := config.Load()

	pool, err := connect(cfg)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	h := handler.New(service.New(repository.New(pool)))

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      h.Routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("wallet api listening on :%s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func connect(cfg config.Config) (*pgxpool.Pool, error) {
	pcfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, err
	}
	if cfg.MaxConns > 0 {
		pcfg.MaxConns = cfg.MaxConns
	}

	// the db sits behind the compose healthcheck but give it a few retries anyway
	for attempt := 1; attempt <= 5; attempt++ {
		pool, err := pgxpool.NewWithConfig(context.Background(), pcfg)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err = pool.Ping(ctx)
			cancel()
			if err == nil {
				return pool, nil
			}
			pool.Close()
		}
		log.Printf("waiting for postgres (attempt %d): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	return nil, err
}
