package employee

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
)

const defaultPageSize = 50

// Store persists employees.
type Store interface {
	// Create returns ErrAlreadyExists when the ID is taken.
	Create(ctx context.Context, e *Employee) error
	Get(ctx context.Context, id string) (*Employee, error)
	// List returns employees ordered by ID, starting after afterID.
	List(ctx context.Context, afterID string, limit int) ([]*Employee, error)
	// Update applies change to the locked, current record and saves the result.
	Update(ctx context.Context, id string, change func(*Employee) error) (*Employee, error)
	Delete(ctx context.Context, id string) error
	// ListMaskable returns the IDs of unmasked employees offboarded at or before cutoff.
	ListMaskable(ctx context.Context, cutoff time.Time) ([]string, error)
}

type Service struct {
	store Store
	audit *audit.Logger
	now   func() time.Time
}

func NewService(store Store, auditLog *audit.Logger, now func() time.Time) *Service {
	return &Service{store: store, audit: auditLog, now: now}
}

func (s *Service) Hire(ctx context.Context, id string, info PersonalInfo, jobTitle string) (*Employee, error) {
	e := &Employee{ID: id, PersonalInfo: &info, JobTitle: jobTitle, HiredAt: s.timestamp()}
	err := s.store.Create(ctx, e)
	s.audit.Record(ctx, audit.Event{Action: audit.EmployeeHire, EmployeeID: id, Err: err})
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) Update(ctx context.Context, id string, info PersonalInfo, jobTitle string) (*Employee, error) {
	e, err := s.store.Update(ctx, id, func(e *Employee) error { return e.Update(info, jobTitle) })
	s.audit.Record(ctx, audit.Event{Action: audit.EmployeeUpdate, EmployeeID: id, Err: err})
	return e, err
}

func (s *Service) Offboard(ctx context.Context, id string) (*Employee, error) {
	e, err := s.store.Update(ctx, id, func(e *Employee) error { return e.Offboard(s.timestamp()) })
	s.audit.Record(ctx, audit.Event{Action: audit.EmployeeOffboard, EmployeeID: id, Err: err})
	return e, err
}

// Delete physically removes the record, whatever its status.
func (s *Service) Delete(ctx context.Context, id, reason string) error {
	err := s.store.Delete(ctx, id)
	s.audit.Record(ctx, audit.Event{Action: audit.EmployeeDelete, EmployeeID: id, Reason: reason, Err: err})
	return err
}

func (s *Service) Get(ctx context.Context, id string) (*Employee, error) {
	return s.store.Get(ctx, id)
}

// List returns one page and the ID to pass as afterID for the next page, which
// is empty on the last page. A pageSize of 0 selects the default.
func (s *Service) List(ctx context.Context, afterID string, pageSize int) (page []*Employee, next string, err error) {
	if pageSize == 0 {
		pageSize = defaultPageSize
	}
	page, err = s.store.List(ctx, afterID, pageSize+1)
	if err != nil {
		return nil, "", err
	}
	if len(page) > pageSize {
		page = page[:pageSize]
		next = page[pageSize-1].ID
	}
	return page, next, nil
}

// MaskOffboarded masks every employee whose retention period is over and returns
// how many it masked. Each employee is its own transaction, so a failed or
// interrupted run is completed by the next one.
func (s *Service) MaskOffboarded(ctx context.Context, retention time.Duration) (int, error) {
	now := s.timestamp()
	ids, err := s.store.ListMaskable(ctx, now.Add(-retention))
	if err != nil {
		return 0, fmt.Errorf("list maskable employees: %w", err)
	}
	masked := 0
	var errs []error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		_, err := s.store.Update(ctx, id, func(e *Employee) error { return e.Mask(now, retention) })
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidState) {
			continue // another run masked it, or an administrator deleted it
		}
		s.audit.Record(ctx, audit.Event{Action: audit.EmployeeMask, EmployeeID: id, Err: err})
		if err != nil {
			errs = append(errs, fmt.Errorf("mask %s: %w", id, err))
			continue
		}
		masked++
	}
	return masked, errors.Join(errs...)
}

// timestamp matches the precision of the DATETIME(6) columns, so a returned
// employee equals the stored one.
func (s *Service) timestamp() time.Time {
	return s.now().UTC().Truncate(time.Microsecond)
}
