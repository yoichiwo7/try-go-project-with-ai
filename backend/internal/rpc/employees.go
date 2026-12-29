package rpc

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	adminv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1"
	employeev1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/employee/v1"
	hrv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
)

type hrServer struct {
	employees *employee.Service
}

func (s *hrServer) HireEmployee(
	ctx context.Context, req *hrv1.HireEmployeeRequest,
) (*hrv1.HireEmployeeResponse, error) {
	e, err := s.employees.Hire(ctx, req.EmployeeId, personalInfoFromProto(req.PersonalInfo), req.JobTitle)
	if err != nil {
		return nil, err
	}
	return &hrv1.HireEmployeeResponse{Employee: employeeToProto(e)}, nil
}

func (s *hrServer) UpdateEmployee(
	ctx context.Context, req *hrv1.UpdateEmployeeRequest,
) (*hrv1.UpdateEmployeeResponse, error) {
	e, err := s.employees.Update(ctx, req.EmployeeId, personalInfoFromProto(req.PersonalInfo), req.JobTitle)
	if err != nil {
		return nil, err
	}
	return &hrv1.UpdateEmployeeResponse{Employee: employeeToProto(e)}, nil
}

func (s *hrServer) OffboardEmployee(
	ctx context.Context, req *hrv1.OffboardEmployeeRequest,
) (*hrv1.OffboardEmployeeResponse, error) {
	e, err := s.employees.Offboard(ctx, req.EmployeeId)
	if err != nil {
		return nil, err
	}
	return &hrv1.OffboardEmployeeResponse{Employee: employeeToProto(e)}, nil
}

func (s *hrServer) GetEmployee(
	ctx context.Context, req *hrv1.GetEmployeeRequest,
) (*hrv1.GetEmployeeResponse, error) {
	e, err := s.employees.Get(ctx, req.EmployeeId)
	if err != nil {
		return nil, err
	}
	return &hrv1.GetEmployeeResponse{Employee: employeeToProto(e)}, nil
}

func (s *hrServer) ListEmployees(
	ctx context.Context, req *hrv1.ListEmployeesRequest,
) (*hrv1.ListEmployeesResponse, error) {
	page, next, err := s.employees.List(ctx, req.PageToken, int(req.PageSize))
	if err != nil {
		return nil, err
	}
	return &hrv1.ListEmployeesResponse{Employees: employeesToProto(page), NextPageToken: next}, nil
}

type adminServer struct {
	employees *employee.Service
}

func (s *adminServer) ListEmployees(
	ctx context.Context, req *adminv1.ListEmployeesRequest,
) (*adminv1.ListEmployeesResponse, error) {
	page, next, err := s.employees.List(ctx, req.PageToken, int(req.PageSize))
	if err != nil {
		return nil, err
	}
	return &adminv1.ListEmployeesResponse{Employees: employeesToProto(page), NextPageToken: next}, nil
}

func (s *adminServer) DeleteEmployee(
	ctx context.Context, req *adminv1.DeleteEmployeeRequest,
) (*adminv1.DeleteEmployeeResponse, error) {
	if err := s.employees.Delete(ctx, req.EmployeeId, req.Reason); err != nil {
		return nil, err
	}
	return &adminv1.DeleteEmployeeResponse{}, nil
}

var genderToProto = map[employee.Gender]employeev1.Gender{
	employee.GenderFemale: employeev1.Gender_GENDER_FEMALE,
	employee.GenderMale:   employeev1.Gender_GENDER_MALE,
	employee.GenderOther:  employeev1.Gender_GENDER_OTHER,
}

var genderFromProto = map[employeev1.Gender]employee.Gender{
	employeev1.Gender_GENDER_FEMALE: employee.GenderFemale,
	employeev1.Gender_GENDER_MALE:   employee.GenderMale,
	employeev1.Gender_GENDER_OTHER:  employee.GenderOther,
}

var statusToProto = map[employee.Status]employeev1.EmployeeStatus{
	employee.StatusActive:     employeev1.EmployeeStatus_EMPLOYEE_STATUS_ACTIVE,
	employee.StatusOffboarded: employeev1.EmployeeStatus_EMPLOYEE_STATUS_OFFBOARDED,
	employee.StatusMasked:     employeev1.EmployeeStatus_EMPLOYEE_STATUS_MASKED,
}

// personalInfoFromProto expects a message that the validate interceptor accepted.
func personalInfoFromProto(p *employeev1.PersonalInfo) employee.PersonalInfo {
	return employee.PersonalInfo{Name: p.Name, Gender: genderFromProto[p.Gender], Age: int(p.Age)}
}

func employeeToProto(e *employee.Employee) *employeev1.Employee {
	p := &employeev1.Employee{
		EmployeeId:   e.ID,
		JobTitle:     e.JobTitle,
		Status:       statusToProto[e.Status()],
		HiredAt:      timestamppb.New(e.HiredAt),
		OffboardedAt: timestampToProto(e.OffboardedAt),
		MaskedAt:     timestampToProto(e.MaskedAt),
	}
	if info := e.PersonalInfo; info != nil {
		p.PersonalInfo = &employeev1.PersonalInfo{
			Name:   info.Name,
			Gender: genderToProto[info.Gender],
			Age:    int32(info.Age), //nolint:gosec // the API and the column limit age to 120
		}
	}
	return p
}

func employeesToProto(page []*employee.Employee) []*employeev1.Employee {
	out := make([]*employeev1.Employee, len(page))
	for i, e := range page {
		out[i] = employeeToProto(e)
	}
	return out
}

func timestampToProto(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}
