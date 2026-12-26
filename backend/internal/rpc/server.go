// Package rpc exposes the employee use cases as two Connect APIs, one for HR
// staff and one for administrators.
package rpc

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/otelconnect"
	"connectrpc.com/validate"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1/adminv1connect"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1/hrv1connect"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/auth"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
)

const maxRequestBytes = 1 << 20

type Deps struct {
	Employees *employee.Service
	Verifier  *auth.Verifier
	AppLog    *slog.Logger
	AccessLog *slog.Logger
	Audit     *audit.Logger
}

// NewHRHandler serves hr.v1 to members of the "hr" group.
func NewHRHandler(d Deps) (http.Handler, error) {
	return newHandler(d, auth.GroupHR, func(s *connect.Server) {
		hrv1connect.RegisterEmployeeServiceHandler(s, &hrServer{employees: d.Employees})
	})
}

// NewAdminHandler serves admin.v1 to members of the "admin" group.
func NewAdminHandler(d Deps) (http.Handler, error) {
	return newHandler(d, auth.GroupAdmin, func(s *connect.Server) {
		adminv1connect.RegisterEmployeeAdminServiceHandler(s, &adminServer{employees: d.Employees})
	})
}

func newHandler(d Deps, group auth.Group, register func(*connect.Server)) (http.Handler, error) {
	// Clients choose the names of unknown methods. As metric attributes, they would
	// use up the series limit and hide the real methods.
	tracing, err := otelconnect.NewServerInterceptor(otelconnect.WithFilter(
		func(_ context.Context, spec connect.Spec) bool { return spec.Schema != nil }))
	if err != nil {
		return nil, fmt.Errorf("create otel interceptor: %w", err)
	}
	server := connect.NewServer(
		tracing,
		logAccess(d.AccessLog),
		translateErrors(d.AppLog),
		requireGroup(d.AppLog, d.Verifier, group, d.Audit),
		validate.NewServerInterceptor(),
	)
	register(server)
	// Without a handler, calls of unknown methods skip the interceptors, and with
	// them authentication and the access log.
	server.SetUnknownHandler(func(_ context.Context, spec connect.Spec, _ connect.ServerStream) error {
		return connect.Errorf(connect.CodeUnimplemented, "%s is not implemented", method(spec))
	})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server, connecthttp.WithReadMaxBytes(maxRequestBytes))
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	return mux, nil
}
