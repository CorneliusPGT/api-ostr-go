package repository

import (
	"context"
	"test/internal/model"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, dept *model.Department) (*model.Department, error)
	GetByID(ctx context.Context, id int) (*model.Department, error)
	Update(ctx context.Context, dept *model.Department) (*model.Department, error)
	Delete(ctx context.Context, id int) error
	ExistsByNameAndParent(ctx context.Context, name string, parentID *int, excludeID int) (bool, error)
	FindDirectChildren(ctx context.Context, parentID int) ([]model.Department, error)
}

type GormDepRepo struct {
	db *gorm.DB
}

func NewDepRepo(db *gorm.DB) DepartmentRepository {
	return &GormDepRepo{
		db: db,
	}
}

func (r *GormDepRepo) Create(ctx context.Context, dept *model.Department) (*model.Department, error) {
	if err := r.db.WithContext(ctx).Create(dept).Error; err != nil {
		return nil, err
	}
	return dept, nil
}

func (r *GormDepRepo) GetByID(ctx context.Context, id int) (*model.Department, error) {
	var d model.Department
	if err := r.db.WithContext(ctx).First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *GormDepRepo) Update(ctx context.Context, dept *model.Department) (*model.Department, error) {
	if err := r.db.WithContext(ctx).Save(dept).Error; err != nil {
		return nil, err
	}
	return dept, nil
}

func (r *GormDepRepo) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&model.Department{}, id).Error
}

func (r *GormDepRepo) ExistsByNameAndParent(ctx context.Context, name string, parentID *int, excludeID int) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&model.Department{}).
		Where("name = ?", name)

	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	} else {
		query = query.Where("parent_id IS NULL")
	}

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}

func (r *GormDepRepo) FindDirectChildren(ctx context.Context, parentID int) ([]model.Department, error) {
	var children []model.Department
	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("name ASC").
		Find(&children).Error
	return children, err
}
