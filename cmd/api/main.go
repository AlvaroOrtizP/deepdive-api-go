package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"deepdive-api/internal/config"
	"deepdive-api/internal/driving"
	"deepdive-api/internal/driving/handler"
	"deepdive-api/internal/migrate"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("no se pudo cargar la configuración", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	var pool *pgxpool.Pool
	if cfg.Database.URL != "" {
		if err := migrate.Up(cfg.Database.URL); err != nil {
			slog.Error("error aplicando migraciones", "error", err)
			os.Exit(1)
		}
		slog.Info("migraciones aplicadas")

		pool, err = pgxpool.New(ctx, cfg.Database.URL)
		if err != nil {
			slog.Error("error creando el pool de base de datos", "error", err)
			os.Exit(1)
		}
		defer pool.Close()

		if err := pool.Ping(ctx); err != nil {
			slog.Error("error conectando a la base de datos", "error", err)
			os.Exit(1)
		}
		slog.Info("conexión a la base de datos establecida")
	} else {
		slog.Warn("no hay URL de base de datos configurada: se omiten migraciones y conexión")
	}

	// Fase 2+: construcción manual de adapters -> usecases -> handler -> router.
	// El pool ya está disponible para los repositorios pgx.
	_ = pool

	server := handler.NewServer()
	router := driving.NewRouter(cfg, server)
	srv := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           router,
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
	}

	go func() {
		slog.Info("servidor escuchando", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("error en el servidor", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("error al apagar el servidor", "error", err)
	}
	slog.Info("servidor detenido")
}
