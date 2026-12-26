package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
)

type employeeRow struct {
	EmployeeID   string `gorm:"primaryKey"`
	Name         *string
	Gender       *string
	Age          *int
	JobTitle     string
	HiredAt      time.Time
	OffboardedAt *time.Time
	MaskedAt     *time.Time
}

func (employeeRow) TableName() string { return "employees" }

type EmployeeStore struct {
	db *gorm.DB
}

var _ employee.Store = (*EmployeeStore)(nil)

func NewEmployeeStore(db *sql.DB) (*EmployeeStore, error) {
	g, err := openGORM(db)
	if err != nil {
		return nil, err
	}
	return &EmployeeStore{db: g}, nil
}

func (s *EmployeeStore) Create(ctx context.Context, e *employee.Employee) error {
	err := s.db.WithContext(ctx).Create(toRow(e)).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return employee.ErrAlreadyExists
	}
	return err
}

func (s *EmployeeStore) Get(ctx context.Context, id string) (*employee.Employee, error) {
	return find(s.db.WithContext(ctx), id)
}

func (s *EmployeeStore) List(ctx context.Context, afterID string, limit int) ([]*employee.Employee, error) {
	var rows []employeeRow
	err := s.db.WithContext(ctx).
		Where("employee_id > ?", afterID).
		Order("employee_id").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	employees := make([]*employee.Employee, len(rows))
	for i := range rows {
		employees[i] = fromRow(&rows[i])
	}
	return employees, nil
}

func (s *EmployeeStore) Update(
	ctx context.Context, id string, change func(*employee.Employee) error,
) (*employee.Employee, error) {
	var updated *employee.Employee
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		e, err := find(tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}), id)
		if err != nil {
			return err
		}
		if err := change(e); err != nil {
			return err
		}
		updated = e
		// Not Save, which inserts a row when the update changes nothing.
		return tx.Select("*").Updates(toRow(e)).Error
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *EmployeeStore) Delete(ctx context.Context, id string) error {
	result := s.db.WithContext(ctx).Delete(&employeeRow{EmployeeID: id})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return employee.ErrNotFound
	}
	return nil
}

func (s *EmployeeStore) ListMaskable(ctx context.Context, cutoff time.Time) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).
		Model(&employeeRow{}).
		Where("masked_at IS NULL AND offboarded_at <= ?", cutoff).
		Order("employee_id").
		Pluck("employee_id", &ids).Error
	return ids, err
}

func find(db *gorm.DB, id string) (*employee.Employee, error) {
	var row employeeRow
	err := db.Take(&row, "employee_id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, employee.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return fromRow(&row), nil
}

func toRow(e *employee.Employee) *employeeRow {
	row := &employeeRow{
		EmployeeID:   e.ID,
		JobTitle:     e.JobTitle,
		HiredAt:      e.HiredAt,
		OffboardedAt: e.OffboardedAt,
		MaskedAt:     e.MaskedAt,
	}
	if info := e.PersonalInfo; info != nil {
		row.Name = &info.Name
		row.Gender = new(string(info.Gender))
		row.Age = &info.Age
	}
	return row
}

func fromRow(row *employeeRow) *employee.Employee {
	e := &employee.Employee{
		ID:           row.EmployeeID,
		JobTitle:     row.JobTitle,
		HiredAt:      row.HiredAt,
		OffboardedAt: row.OffboardedAt,
		MaskedAt:     row.MaskedAt,
	}
	// A CHECK constraint keeps the three columns set until the row is masked.
	if row.MaskedAt == nil {
		e.PersonalInfo = &employee.PersonalInfo{
			Name:   *row.Name,
			Gender: employee.Gender(*row.Gender),
			Age:    *row.Age,
		}
	}
	return e
}
