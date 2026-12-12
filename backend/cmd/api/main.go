// Command api is the composition root of the SaySpend REST API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	// The container image has no timezone database.
	_ "time/tzdata"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	apihttp "github.com/kitsada8621/sayspend-app/internal/handler/http"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/config"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/postgres"
	"github.com/kitsada8621/sayspend-app/migrations"
)

const listenAddress = ":8080"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// Local development only: in containers the variables are already set.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// The parse error may quote a line of the file, which can hold a secret.
		return errors.New("cannot load the local env file")
	}

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		return err
	}

	clock := valueobject.NewClock(time.Now, cfg.Location)
	logger.Info("api starting", "address", listenAddress, "currentMonth", clock.CurrentMonth().String())

	return apihttp.NewApp(logger).Listen(listenAddress, fiber.ListenConfig{
		GracefulContext:       ctx,
		DisableStartupMessage: true,
	})
}
