// Command api arranca el servidor HTTP de Nidos.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	// Las zonas horarias van en el binario: la imagen de Docker no las trae.
	_ "time/tzdata"

	"nidos/internal/platform/config"
	"nidos/internal/platform/database"
	"nidos/internal/platform/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

// run crea las piezas, las conecta y atiende hasta recibir una señal de parada.
func run() error {
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := cfg.ValidateJWTSecret(); err != nil {
		return err
	}

	// Se comprueba al arrancar que la carpeta de fotos se puede crear.
	if err := storage.NewDisk(cfg.UploadsDir).Ensure(); err != nil {
		return fmt.Errorf("uploads folder: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	openCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	db, err := database.Open(openCtx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := database.Migrate(openCtx, db, cfg.DBDriver); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           newHandler(db, cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "port", cfg.HTTPPort, "database", cfg.DBDriver)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		// Espera a que terminen las peticiones en curso.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
