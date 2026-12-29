package rpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"connectrpc.com/connect/v2"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/auth"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
)

type callerKey struct{}

// logAccess writes one record per RPC, rejected ones included. It runs outside
// requireGroup, which reports the caller back through a pointer in the context.
func logAccess(log *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			start := time.Now()
			caller := new(auth.Identity)
			err := next(context.WithValue(ctx, callerKey{}, caller), spec, stream)

			// The same spelling as in the spans of otelconnect.
			code := "OK"
			if err != nil {
				code = strings.ToUpper(connect.CodeOf(err).String())
			}
			info, _ := connect.CallInfoForServerContext(ctx)
			log.LogAttrs(ctx, slog.LevelInfo, "rpc",
				slog.String("rpc.method", method(spec)),
				slog.String("rpc.response.status_code", code),
				slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
				slog.String("client.address", info.PeerAddr),
				slog.String("user_agent.original", info.RequestHeader().Get("User-Agent")),
				slog.String("user.id", caller.Subject),
			)
			return err
		}
	}
}

// method returns the RPC method as OpenTelemetry writes it, without the leading slash.
func method(spec connect.Spec) string {
	return strings.TrimPrefix(spec.Procedure, "/")
}

var domainErrorCodes = []struct {
	err  error
	code connect.Code
}{
	{employee.ErrNotFound, connect.CodeNotFound},
	{employee.ErrAlreadyExists, connect.CodeAlreadyExists},
	{employee.ErrInvalidState, connect.CodeFailedPrecondition},
	{context.Canceled, connect.CodeCanceled},
	{context.DeadlineExceeded, connect.CodeDeadlineExceeded},
}

// translateErrors turns domain errors into Connect errors. It logs any other
// error, or a panic, and hides it from the client.
func translateErrors(log *slog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = internalError(ctx, log, spec, fmt.Errorf("panic: %v\n%s", r, debug.Stack()))
				}
			}()
			err = next(ctx, spec, stream)
			if err == nil {
				return nil
			}
			if _, ok := errors.AsType[*connect.Error](err); ok {
				return err
			}
			for _, d := range domainErrorCodes {
				if errors.Is(err, d.err) {
					return connect.NewError(d.code, err.Error()).WithCause(err)
				}
			}
			return internalError(ctx, log, spec, err)
		}
	}
}

func internalError(ctx context.Context, log *slog.Logger, spec connect.Spec, err error) error {
	log.ErrorContext(ctx, "rpc failed", "rpc.method", method(spec), "error.message", err.Error())
	return connect.NewError(connect.CodeInternal, "internal error").WithCause(err)
}

// requireGroup authenticates the bearer token and rejects callers outside group.
func requireGroup(log *slog.Logger, verifier *auth.Verifier, group auth.Group, auditLog *audit.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			info, _ := connect.CallInfoForServerContext(ctx)
			scheme, token, _ := strings.Cut(info.RequestHeader().Get("Authorization"), " ")
			if !strings.EqualFold(scheme, "Bearer") || token == "" {
				return connect.NewError(connect.CodeUnauthenticated, "missing bearer token")
			}
			identity, err := verifier.Verify(ctx, token)
			if err != nil {
				// The cause can be an unreachable identity provider, which the client cannot see.
				log.WarnContext(ctx, "token rejected", "error.message", err.Error())
				return connect.NewError(connect.CodeUnauthenticated, "invalid bearer token").WithCause(err)
			}
			if caller, ok := ctx.Value(callerKey{}).(*auth.Identity); ok {
				*caller = identity
			}
			ctx = audit.WithActor(ctx, audit.Actor{ID: identity.Subject, Email: identity.Email})
			if !identity.InGroup(group) {
				err := connect.Errorf(connect.CodePermissionDenied, "%s requires the %q group", spec.Procedure, group)
				auditLog.Record(ctx, audit.Event{Action: audit.AccessDenied, Method: method(spec), Err: err})
				return err
			}
			return next(ctx, spec, stream)
		}
	}
}
