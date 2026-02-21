package department_test

import (
	"context"
	"testing"

	"test/internal/model"
	"test/internal/repository"
	depService "test/internal/service/depService"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&model.Department{})
	require.NoError(t, err)

	return db
}

func TestDepartmentService_Create(t *testing.T) {
	db := setupTestDB(t)
	deptRepo := repository.NewDepRepo(db)
	empRepo := repository.NewEmpRepo(db)

	svc := depService.NewDepartmentService(deptRepo, empRepo)

	t.Run("успешное создание подразделения", func(t *testing.T) {
		ctx := context.Background()
		name := "IT-отдел"

		dept, err := svc.Create(ctx, name, nil)
		require.NoError(t, err)
		assert.NotZero(t, dept.ID)
		assert.Equal(t, name, dept.Name)
		assert.Nil(t, dept.ParentID)
	})

	t.Run("нельзя создать подразделеник с пустым именем", func(t *testing.T) {
		ctx := context.Background()

		_, err := svc.Create(ctx, "", nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Некоррект")
	})

	t.Run("нельзя создать два подразделения с одинаковым именем на одном уровне", func(t *testing.T) {
		ctx := context.Background()

		_, err := svc.Create(ctx, "Продажи", nil)
		require.NoError(t, err)

		_, err = svc.Create(ctx, "Продажи", nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "уже существует")
	})
}
