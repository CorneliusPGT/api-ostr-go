package repository

import (
	"context"
	"test/internal/model"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(ctx context.Context, emp *model.Employee) error
	FindByDepartmentID(ctx context.Context, departmentID int) ([]model.Employee, error)
	UpdateDepartmentID(ctx context.Context, oldID int, newID int) (int, error)
	DeleteByDepartmentID(ctx context.Context, departmentID int) error
}

type GormEmpRepo struct {
	db *gorm.DB
}

func NewEmpRepo(db *gorm.DB) EmployeeRepository {
	return &GormEmpRepo{
		db: db,
	}
}

func (r *GormEmpRepo) Create(ctx context.Context, dept *model.Employee) error {
	return r.db.Create(dept).Error
}

func (r *GormEmpRepo) FindByDepartmentID(ctx context.Context, departmentID int) ([]model.Employee, error) {
	var employees []model.Employee

	err := r.db.Where("department_id = ?", departmentID).Order("full_name ASC, created_at ASC").Find(&employees).Error

	if err != nil {
		return nil, err
	}
	return employees, nil
}

func (r *GormEmpRepo) UpdateDepartmentID(ctx context.Context, oldID int, newID int) (int, error) {
	result := r.db.Model(&model.Employee{}).
		Where("department_id = ?", oldID).
		Update("department_id", newID)

	if result.Error != nil {
		return 0, result.Error
	}

	return int(result.RowsAffected), nil
}

func (r *GormEmpRepo) DeleteByDepartmentID(ctx context.Context, departmentID int) error {
	return r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Delete(&model.Employee{}).Error
}
