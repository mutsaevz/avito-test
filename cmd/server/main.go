// Command server — точка входа: конфиг, миграции, пул БД, сервисный слой, HTTP-сервер.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-test/room-booking/internal/config"
	"github.com/avito-test/room-booking/internal/migrate"
	"github.com/avito-test/room-booking/internal/repository/postgres"
	"github.com/avito-test/room-booking/internal/service"
	httptransport "github.com/avito-test/room-booking/internal/transport/http"
)

func main() {
	// Загружаем окружение (дефолты совместимы с docker-compose).
	cfg := config.Load()

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	// Применяем SQL-миграции до приёма трафика.
	if err := migrate.Up(ctx, pool.P, cfg.MigrationsPath); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	svc := service.New(pool, cfg.JWTSecret)
	handler := httptransport.NewRouter(svc)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	// Graceful shutdown по SIGINT/SIGTERM (корректно для Docker).
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
