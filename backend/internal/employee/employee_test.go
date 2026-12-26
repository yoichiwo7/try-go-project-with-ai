package employee_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
)

const retention = 90 * 24 * time.Hour

var now = time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)

func newEmployee(status employee.Status) *employee.Employee {
	e := &employee.Employee{ID: "E1", PersonalInfo: &employee.PersonalInfo{Name: "Aiko"}, HiredAt: now}
	left := now.Add(-retention)
	switch status {
	case employee.StatusActive:
	case employee.StatusOffboarded:
		e.OffboardedAt = &left
	case employee.StatusMasked:
		e.OffboardedAt, e.MaskedAt, e.PersonalInfo = &left, &now, nil
	}
	return e
}

func TestLifecycleAllowsOnlyDocumentedTransitions(t *testing.T) {
	operations := map[string]func(*employee.Employee) error{
		"update":   func(e *employee.Employee) error { return e.Update(employee.PersonalInfo{Name: "Ai"}, "Lead") },
		"offboard": func(e *employee.Employee) error { return e.Offboard(now) },
		"mask":     func(e *employee.Employee) error { return e.Mask(now, retention) },
	}
	tests := []struct {
		from      employee.Status
		operation string
		want      employee.Status // empty when the operation is rejected
	}{
		{employee.StatusActive, "update", employee.StatusActive},
		{employee.StatusActive, "offboard", employee.StatusOffboarded},
		{employee.StatusActive, "mask", ""},
		{employee.StatusOffboarded, "update", ""},
		{employee.StatusOffboarded, "offboard", ""},
		{employee.StatusOffboarded, "mask", employee.StatusMasked},
		{employee.StatusMasked, "update", ""},
		{employee.StatusMasked, "offboard", ""},
		{employee.StatusMasked, "mask", ""},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"/"+tt.operation, func(t *testing.T) {
			e := newEmployee(tt.from)
			err := operations[tt.operation](e)
			if tt.want == "" {
				if !errors.Is(err, employee.ErrInvalidState) {
					t.Errorf("error = %v, want ErrInvalidState", err)
				}
				if e.Status() != tt.from {
					t.Errorf("status = %s, want it unchanged", e.Status())
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if e.Status() != tt.want {
				t.Errorf("status = %s, want %s", e.Status(), tt.want)
			}
		})
	}
}

func TestMaskWaitsForTheRetentionPeriod(t *testing.T) {
	e := newEmployee(employee.StatusOffboarded)
	almost := now.Add(-time.Microsecond)
	if err := e.Mask(almost, retention); !errors.Is(err, employee.ErrInvalidState) {
		t.Errorf("error = %v, want ErrInvalidState before the period is over", err)
	}
	if e.PersonalInfo == nil {
		t.Error("personal info was cleared before the period is over")
	}
	if err := e.Mask(now, retention); err != nil {
		t.Fatal(err)
	}
	if e.PersonalInfo != nil {
		t.Error("personal info is still present after masking")
	}
}
