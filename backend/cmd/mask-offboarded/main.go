// Command mask-offboarded clears the personal info of employees whose retention
// period is over. It is a batch job: run it on a schedule. Repeated runs are safe.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/telemetry"
)

type config struct {
	DatabaseDSN string `env:"DATABASE_DSN,required"`
	// Retention is the time between offboarding and masking.
	Retention time.Duration `env:"MASK_RETENTION" envDefault:"2160h"`
}

func main() {
	if err := run(); err != nil {
		slog.Error("masking failed", "error", err)
		os.Exit(1)
	}
}

func run() (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := env.ParseAs[config]()
	if err != nil {
		return err
	}
	if cfg.Retention < 0 {
		return errors.New("MASK_RETENTION must not be negative")
	}
	tel, err := telemetry.Setup(ctx, "mask-offboarded")
	if err != nil {
		return err
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		err = errors.Join(err, tel.Shutdown(flushCtx))
	}()

	db, err := mysql.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	store, err := mysql.NewEmployeeStore(db)
	if err != nil {
		return err
	}

	ctx = audit.WithActor(ctx, audit.Actor{ID: "mask-offboarded"})
	service := employee.NewService(store, audit.NewLogger(tel.AuditLog), time.Now)
	masked, err := service.MaskOffboarded(ctx, cfg.Retention)
	tel.AppLog.InfoContext(ctx, "masking finished", "masked", masked, "retention", cfg.Retention.String())
	return err
}
