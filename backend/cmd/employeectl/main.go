// Command employeectl calls the HR and admin APIs from a terminal.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/ctl"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := ctl.NewCommand().ExecuteContext(ctx); err != nil {
		stop()
		os.Exit(1) //nolint:gocritic // stop already ran
	}
}
