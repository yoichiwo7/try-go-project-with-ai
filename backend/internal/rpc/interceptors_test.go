package rpc

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"connectrpc.com/connect/v2"
)

func TestUnexpectedErrorsAreHiddenFromTheClient(t *testing.T) {
	const secret = "bad value 'Aiko Tanaka'"
	for name, rpc := range map[string]func() error{
		"error": func() error { return errors.New(secret) },
		"panic": func() error { panic(secret) },
	} {
		t.Run(name, func(t *testing.T) {
			call := translateErrors(slog.New(slog.DiscardHandler))(
				func(context.Context, connect.Spec, connect.ServerStream) error { return rpc() })

			got, ok := errors.AsType[*connect.Error](call(t.Context(), connect.Spec{}, nil))
			if !ok || got.Code() != connect.CodeInternal || got.Message() != "internal error" {
				t.Errorf("error = %v, want code internal without the cause", got)
			}
		})
	}
}
