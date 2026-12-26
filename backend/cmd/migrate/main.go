// Command migrate applies pending database migrations.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/caarlos0/env/v11"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql"
)

type config struct {
	DatabaseDSN string `env:"DATABASE_DSN,required"`
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations are up to date")
}

func run(ctx context.Context) error {
	cfg, err := env.ParseAs[config]()
	if err != nil {
		return err
	}
	db, err := mysql.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	return mysql.Migrate(ctx, db)
}
