// Package employee holds the employee domain: its data, lifecycle, and use cases.
// See docs/domain/employee.md.
package employee

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound      = errors.New("employee not found")
	ErrAlreadyExists = errors.New("employee already exists")
	// ErrInvalidState means that the lifecycle does not allow the operation.
	ErrInvalidState = errors.New("operation not allowed in the current status")
)

type Status string

const (
	StatusActive     Status = "active"
	StatusOffboarded Status = "offboarded"
	StatusMasked     Status = "masked"
)

type Gender string

const (
	GenderFemale Gender = "female"
	GenderMale   Gender = "male"
	GenderOther  Gender = "other"
)

// PersonalInfo groups every field that masking clears, so a partly masked
// employee cannot be represented.
type PersonalInfo struct {
	Name   string
	Gender Gender
	Age    int
}

type Employee struct {
	ID string
	// PersonalInfo is nil once the employee is masked.
	PersonalInfo *PersonalInfo
	JobTitle     string
	HiredAt      time.Time
	OffboardedAt *time.Time
	MaskedAt     *time.Time
}

func (e *Employee) Status() Status {
	switch {
	case e.MaskedAt != nil:
		return StatusMasked
	case e.OffboardedAt != nil:
		return StatusOffboarded
	default:
		return StatusActive
	}
}

func (e *Employee) Update(info PersonalInfo, jobTitle string) error {
	if err := e.requireStatus(StatusActive); err != nil {
		return err
	}
	e.PersonalInfo = &info
	e.JobTitle = jobTitle
	return nil
}

func (e *Employee) Offboard(now time.Time) error {
	if err := e.requireStatus(StatusActive); err != nil {
		return err
	}
	e.OffboardedAt = &now
	return nil
}

// Mask clears the personal info of an employee whose retention period is over.
func (e *Employee) Mask(now time.Time, retention time.Duration) error {
	if err := e.requireStatus(StatusOffboarded); err != nil {
		return err
	}
	if e.OffboardedAt.Add(retention).After(now) {
		return fmt.Errorf("%w: retention period is not over", ErrInvalidState)
	}
	e.PersonalInfo = nil
	e.MaskedAt = &now
	return nil
}

func (e *Employee) requireStatus(want Status) error {
	if got := e.Status(); got != want {
		return fmt.Errorf("%w: status is %s, want %s", ErrInvalidState, got, want)
	}
	return nil
}
