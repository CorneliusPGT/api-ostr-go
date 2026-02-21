package department

import (
	"context"
	"errors"
	"strings"
	"test/internal/model"
	"test/internal/repository"
)

type DepartmentService interface {
	Create(ctx context.Context, name string, parentID *int) (*model.Department, error)
	Get(ctx context.Context, id int, depth int, include bool) (*model.DepartmentTree, error)
	Update(ctx context.Context, id int, name *string, parentID *int) (*model.Department, error)
	Delete(ctx context.Context, id int, mode model.DeleteMode, reasignID *int) error
}

type departmentService struct {
	repo    repository.DepartmentRepository
	empRepo repository.EmployeeRepository
}

func NewDepartmentService(repo repository.DepartmentRepository, empRepo repository.EmployeeRepository) DepartmentService {
	return &departmentService{
		repo:    repo,
		empRepo: empRepo,
	}
}

func (s *departmentService) Create(ctx context.Context, name string, parentID *int) (*model.Department, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return nil, model.ErrInvalidString
	}
	exists, err := s.repo.ExistsByNameAndParent(ctx, name, parentID, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, model.ErrDuplicateName
	}
	dept := &model.Department{
		Name:     name,
		ParentID: parentID,
	}
	return s.repo.Create(ctx, dept)
}

func (s *departmentService) Delete(ctx context.Context, id int, mode model.DeleteMode, reassignTo *int) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.ErrDepartmentNotFound
	}

	switch mode {
	case model.Cascade:
		return s.deleteRecursive(ctx, id)

	case model.Reassign:
		if reassignTo == nil {
			return model.ErrReassignTargetRequired
		}
		targetID := *reassignTo
		if targetID == id {
			return errors.New("нельзя переводить в самого себя")
		}
		_, err := s.repo.GetByID(ctx, targetID)
		if err != nil {
			return model.ErrReassignTargetNotFound
		}

		_, err = s.empRepo.UpdateDepartmentID(ctx, id, targetID)
		if err != nil {
			return err
		}

		return s.repo.Delete(ctx, id)

	default:
		return errors.New("неизвестный mode")
	}
}

func (s *departmentService) Get(ctx context.Context, id int, depth int, include bool) (*model.DepartmentTree, error) {
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}
	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	tree := &model.DepartmentTree{
		Department: *dept,
	}

	if include {
		employees, err := s.empRepo.FindByDepartmentID(ctx, id)
		if err != nil {
			return nil, err
		}
		tree.Employees = employees
	}

	if depth > 1 {
		children, err := s.repo.FindDirectChildren(ctx, id)
		if err != nil {
			return nil, err
		}

		for _, child := range children {
			childTree, err := s.Get(ctx, child.ID, depth-1, include)
			if err == nil {
				tree.Children = append(tree.Children, *childTree)
			}
		}
	}

	return tree, nil
}

func (s *departmentService) Update(ctx context.Context, id int, name *string, parentID *int) (*model.Department, error) {
	dept, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" || len(trimmed) > 200 {
			return nil, model.ErrInvalidString
		}

		exists, err := s.repo.ExistsByNameAndParent(ctx, trimmed, dept.ParentID, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, model.ErrDuplicateName
		}
		dept.Name = trimmed
	}

	if parentID != nil {
		if *parentID == id {
			return nil, model.ErrSelfParent
		}
		if s.isInSubtree(ctx, id, *parentID) {
			return nil, model.ErrWouldCreateCycle
		}
		dept.ParentID = parentID
	}

	return s.repo.Update(ctx, dept)
}

func (s *departmentService) deleteRecursive(ctx context.Context, id int) error {
	children, err := s.repo.FindDirectChildren(ctx, id)
	if err != nil {
		return err
	}

	for _, child := range children {
		if err := s.deleteRecursive(ctx, child.ID); err != nil {
			return err
		}
	}

	if err := s.empRepo.DeleteByDepartmentID(ctx, id); err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func (s *departmentService) isInSubtree(ctx context.Context, rootID int, potentialDescendantID int) bool {
	if rootID == potentialDescendantID {
		return true
	}

	children, _ := s.repo.FindDirectChildren(ctx, rootID)
	for _, child := range children {
		if s.isInSubtree(ctx, child.ID, potentialDescendantID) {
			return true
		}
	}
	return false
}
