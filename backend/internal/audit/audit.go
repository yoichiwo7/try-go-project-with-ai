// Package audit records who did what to which employee. Events never carry
// personal info of the employee.
package audit

import (
	"context"
	"log/slog"
)

type Action string

const (
	EmployeeHire     Action = "employee.hire"
	EmployeeUpdate   Action = "employee.update"
	EmployeeOffboard Action = "employee.offboard"
	EmployeeDelete   Action = "employee.delete"
	EmployeeMask     Action = "employee.mask"
	AccessDenied     Action = "access.denied"
)

// Actor is the user or the program that performs an action.
type Actor struct {
	ID    string
	Email string
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

type Event struct {
	Action     Action
	EmployeeID string
	Reason     string
	// Method is the API method of a denied call.
	Method string
	// Err is the result of the action. Nil means that it succeeded.
	Err error
}

type Logger struct {
	log *slog.Logger
}

func NewLogger(log *slog.Logger) *Logger {
	return &Logger{log: log}
}

func (l *Logger) Record(ctx context.Context, e Event) {
	actor, _ := ctx.Value(actorKey{}).(Actor)
	outcome := "success"
	if e.Err != nil {
		outcome = "failure"
	}
	attrs := []slog.Attr{
		slog.String("audit.action", string(e.Action)),
		slog.String("audit.outcome", outcome),
		slog.String("user.id", actor.ID),
	}
	if e.Err != nil {
		attrs = append(attrs, slog.String("error.message", e.Err.Error()))
	}
	if actor.Email != "" {
		attrs = append(attrs, slog.String("user.email", actor.Email))
	}
	if e.EmployeeID != "" {
		attrs = append(attrs, slog.String("employee.id", e.EmployeeID))
	}
	if e.Method != "" {
		attrs = append(attrs, slog.String("rpc.method", e.Method))
	}
	if e.Reason != "" {
		attrs = append(attrs, slog.String("audit.reason", e.Reason))
	}
	l.log.LogAttrs(ctx, slog.LevelInfo, string(e.Action), attrs...)
}
