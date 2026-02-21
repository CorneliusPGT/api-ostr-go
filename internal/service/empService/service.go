package employee

import (
	"context"
	"strings"
	"test/internal/model"
	"test/internal/repository"
)

type EmployeeService interface {
	Create(ctx context.Context, deptID int, req *model.CreateEmployeeRequest) (*model.Employee, error)
}

type employeeService struct {
	repo     repository.EmployeeRepository
	deptRepo repository.DepartmentRepository
}

func (s *employeeService) Create(ctx context.Context, deptID int, req *model.CreateEmployeeRequest) (*model.Employee, error) {
	if _, err := s.deptRepo.GetByID(ctx, deptID); err != nil {
		return nil, model.ErrDepartmentNotFound
	}
	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" || len(fullName) > 200 {
		return nil, model.ErrInvalidString
	}
	position := strings.TrimSpace(req.Position)
	if position == "" || len(position) > 200 {
		return nil, model.ErrInvalidString
	}
	emp := &model.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      req.HiredAt,
	}

	if err := s.repo.Create(ctx, emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func NewEmployeeService(repo repository.EmployeeRepository, deptRepo repository.DepartmentRepository) EmployeeService {
	return &employeeService{
		repo:     repo,
		deptRepo: deptRepo,
	}
}
