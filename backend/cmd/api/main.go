// Command api serves the HR API and the admin API on separate listeners.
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

	"github.com/caarlos0/env/v11"
	"golang.org/x/sync/errgroup"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/auth"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/rpc"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/telemetry"
)

const shutdownTimeout = 10 * time.Second

type config struct {
	DatabaseDSN  string `env:"DATABASE_DSN,required"`
	HRAddr       string `env:"HR_API_ADDR" envDefault:"localhost:8080"`
	AdminAddr    string `env:"ADMIN_API_ADDR" envDefault:"localhost:8081"`
	OIDCIssuer   string `env:"OIDC_ISSUER,required"`
	OIDCAudience string `env:"OIDC_AUDIENCE,required"`
}

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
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
	tel, err := telemetry.Setup(ctx, "employee-api")
	if err != nil {
		return err
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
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
	verifier, err := auth.NewVerifier(ctx, cfg.OIDCIssuer, cfg.OIDCAudience)
	if err != nil {
		return err
	}

	auditLog := audit.NewLogger(tel.AuditLog)
	deps := rpc.Deps{
		Employees: employee.NewService(store, auditLog, time.Now),
		Verifier:  verifier,
		AppLog:    tel.AppLog,
		AccessLog: tel.AccessLog,
		Audit:     auditLog,
	}
	hr, err := rpc.NewHRHandler(deps)
	if err != nil {
		return err
	}
	admin, err := rpc.NewAdminHandler(deps)
	if err != nil {
		return err
	}

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return serve(ctx, tel.AppLog, "hr", cfg.HRAddr, hr) })
	group.Go(func() error { return serve(ctx, tel.AppLog, "admin", cfg.AdminAddr, admin) })
	return group.Wait()
}

// serve runs until ctx is done, then waits for in-flight requests.
func serve(ctx context.Context, log *slog.Logger, name, addr string, handler http.Handler) error {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true) // for gRPC clients
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		Protocols:         protocols,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	log.InfoContext(ctx, "listening", "api", name, "address", addr)

	select {
	case err := <-failed:
		return fmt.Errorf("serve %s API: %w", name, err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
