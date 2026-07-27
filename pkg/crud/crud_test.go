package crud

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestUser is a test model used for CRUD testing.
type TestUser struct {
	ID    uint   `gorm:"primarykey"`
	Name  string `gorm:"column:name"`
	Email string `gorm:"column:email"`
	Age   int    `gorm:"column:age"`
}

func (TestUser) TableName() string {
	return "test_users"
}

// setupTestDB creates an in-memory SQLite database and migrates the test model.
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err, "failed to open in-memory SQLite")

	err = db.AutoMigrate(&TestUser{})
	require.NoError(t, err, "failed to migrate test model")

	return db
}

// seedUsers inserts test users into the database.
func seedUsers(t *testing.T, db *gorm.DB) {
	t.Helper()

	users := []TestUser{
		{Name: "Alice", Email: "alice@example.com", Age: 30},
		{Name: "Bob", Email: "bob@example.com", Age: 25},
		{Name: "Charlie", Email: "charlie@example.com", Age: 35},
		{Name: "Diana", Email: "diana@example.com", Age: 28},
		{Name: "Eve", Email: "eve@example.com", Age: 32},
	}

	for _, u := range users {
		result := db.Create(&u)
		require.NoError(t, result.Error, "failed to seed user %s", u.Name)
	}
}

func TestService_Create(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()

	t.Run("create successfully", func(t *testing.T) {
		user := &TestUser{Name: "Frank", Email: "frank@example.com", Age: 40}
		err := svc.Create(ctx, user)
		require.NoError(t, err)
		assert.NotZero(t, user.ID, "ID should be populated after create")
	})

	t.Run("create with duplicate email (no unique constraint)", func(t *testing.T) {
		user := &TestUser{Name: "Grace", Email: "grace@example.com", Age: 22}
		err := svc.Create(ctx, user)
		require.NoError(t, err)
		assert.NotZero(t, user.ID)
	})
}

func TestService_Get(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()
	seedUsers(t, db)

	t.Run("get existing record", func(t *testing.T) {
		user, err := svc.Get(ctx, uint(1))
		require.NoError(t, err)
		require.NotNil(t, user)
		assert.Equal(t, "Alice", user.Name)
		assert.Equal(t, "alice@example.com", user.Email)
		assert.Equal(t, 30, user.Age)
	})

	t.Run("get non-existent record returns nil, nil", func(t *testing.T) {
		user, err := svc.Get(ctx, uint(999))
		require.NoError(t, err)
		assert.Nil(t, user, "non-existent record should return nil")
	})

	t.Run("get with different id type", func(t *testing.T) {
		user, err := svc.Get(ctx, 3)
		require.NoError(t, err)
		require.NotNil(t, user)
		assert.Equal(t, "Charlie", user.Name)
	})
}

func TestService_List(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()
	seedUsers(t, db)

	t.Run("list all with default pagination", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(5), total, "total should be 5")
		assert.Len(t, users, 5, "should return all 5 users")
	})

	t.Run("list with pagination", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{}, Page{Page: 1, PageSize: 2})
		require.NoError(t, err)
		assert.Equal(t, int64(5), total, "total should be 5 regardless of pagination")
		assert.Len(t, users, 2, "should return 2 users on page 1")

		// Page 2
		users2, total2, err := svc.List(ctx, Filter{}, Page{Page: 2, PageSize: 2})
		require.NoError(t, err)
		assert.Equal(t, int64(5), total2, "total should be 5")
		assert.Len(t, users2, 2, "should return 2 users on page 2")

		// Page 3 (last partial page)
		users3, total3, err := svc.List(ctx, Filter{}, Page{Page: 3, PageSize: 2})
		require.NoError(t, err)
		assert.Equal(t, int64(5), total3, "total should be 5")
		assert.Len(t, users3, 1, "should return 1 user on page 3")
	})

	t.Run("list with exact condition", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Conditions: map[string]any{"age": 30},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, users, 1)
		if len(users) > 0 {
			assert.Equal(t, "Alice", users[0].Name)
		}
	})

	t.Run("list with LIKE condition", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Like: map[string]string{"name": "%li%"},
		}, DefaultPage())
		require.NoError(t, err)
		// "li" matches "Alice" and "Charlie"
		assert.Equal(t, int64(2), total)
		assert.Len(t, users, 2)
	})

	t.Run("list with IN condition", func(t *testing.T) {
		_, total, err := svc.List(ctx, Filter{
			In: map[string][]any{"age": {25, 35}},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
	})

	t.Run("list with GTE condition", func(t *testing.T) {
		_, total, err := svc.List(ctx, Filter{
			Gte: map[string]any{"age": 32},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
	})

	t.Run("list with LTE condition", func(t *testing.T) {
		_, total, err := svc.List(ctx, Filter{
			Lte: map[string]any{"age": 28},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
	})

	t.Run("list with ordering", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Order: "age desc",
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(5), total)
		if len(users) == 5 {
			assert.Equal(t, "Charlie", users[0].Name) // age 35
			assert.Equal(t, "Eve", users[1].Name)     // age 32
		}
	})

	t.Run("list with combined filters", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Conditions: map[string]any{"age": 25},
			Like:       map[string]string{"name": "B%"},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, users, 1)
		if len(users) > 0 {
			assert.Equal(t, "Bob", users[0].Name)
		}
	})

	t.Run("list with empty result", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Conditions: map[string]any{"name": "NonExistent"},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(0), total)
		assert.Empty(t, users)
	})

	t.Run("list max page size cap", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{}, Page{Page: 1, PageSize: 200})
		require.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, users, 5, "should be capped at 5 since we only have 5 records (limit capped at 100)")
	})

	t.Run("list with zero page defaults to page 1", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{}, Page{Page: 0, PageSize: 2})
		require.NoError(t, err)
		assert.Equal(t, int64(5), total)
		assert.Len(t, users, 2)
		assert.Equal(t, "Alice", users[0].Name)
	})
}

func TestService_Update(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()
	seedUsers(t, db)

	t.Run("update existing record", func(t *testing.T) {
		err := svc.Update(ctx, uint(1), map[string]any{
			"name": "Alice Updated",
			"age":  31,
		})
		require.NoError(t, err)

		// Verify the update
		user, err := svc.Get(ctx, uint(1))
		require.NoError(t, err)
		require.NotNil(t, user)
		assert.Equal(t, "Alice Updated", user.Name)
		assert.Equal(t, 31, user.Age)
		// Email should remain unchanged
		assert.Equal(t, "alice@example.com", user.Email)
	})

	t.Run("update non-existent record returns error", func(t *testing.T) {
		err := svc.Update(ctx, uint(999), map[string]any{
			"name": "Ghost",
		})
		require.Error(t, err)
		assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "should return gorm.ErrRecordNotFound")
	})
}

func TestService_Delete(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()
	seedUsers(t, db)

	t.Run("delete existing record", func(t *testing.T) {
		err := svc.Delete(ctx, uint(1))
		require.NoError(t, err)

		// Verify deletion
		user, err := svc.Get(ctx, uint(1))
		require.NoError(t, err)
		assert.Nil(t, user, "deleted record should return nil")
	})

	t.Run("delete non-existent record returns error", func(t *testing.T) {
		err := svc.Delete(ctx, uint(999))
		require.Error(t, err)
		assert.True(t, errors.Is(err, gorm.ErrRecordNotFound), "should return gorm.ErrRecordNotFound")
	})
}

func TestPage_DefaultPage(t *testing.T) {
	p := DefaultPage()
	assert.Equal(t, 1, p.Page)
	assert.Equal(t, 20, p.PageSize)
}

func TestPage_Offset(t *testing.T) {
	t.Run("page 1 offset", func(t *testing.T) {
		p := Page{Page: 1, PageSize: 20}
		assert.Equal(t, 0, p.Offset())
	})

	t.Run("page 2 offset", func(t *testing.T) {
		p := Page{Page: 2, PageSize: 10}
		assert.Equal(t, 10, p.Offset())
	})

	t.Run("page 0 defaults to 1", func(t *testing.T) {
		p := Page{Page: 0, PageSize: 10}
		assert.Equal(t, 0, p.Offset())
	})
}

func TestPage_Limit(t *testing.T) {
	t.Run("default limit", func(t *testing.T) {
		p := Page{Page: 1, PageSize: 0}
		assert.Equal(t, 20, p.Limit())
	})

	t.Run("normal limit", func(t *testing.T) {
		p := Page{Page: 1, PageSize: 50}
		assert.Equal(t, 50, p.Limit())
	})

	t.Run("capped at 100", func(t *testing.T) {
		p := Page{Page: 1, PageSize: 200}
		assert.Equal(t, 100, p.Limit())
	})
}

func TestFilter_Combined(t *testing.T) {
	db := setupTestDB(t)
	svc := New[TestUser](db)
	ctx := context.Background()
	seedUsers(t, db)

	t.Run("GTE and LTE combined range", func(t *testing.T) {
		_, total, err := svc.List(ctx, Filter{
			Gte: map[string]any{"age": 28},
			Lte: map[string]any{"age": 32},
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(3), total)
		// Should be Alice(30), Diana(28), Eve(32)
	})

	t.Run("LTE and Order combined", func(t *testing.T) {
		users, total, err := svc.List(ctx, Filter{
			Lte:   map[string]any{"age": 30},
			Order: "age asc",
		}, DefaultPage())
		require.NoError(t, err)
		assert.Equal(t, int64(3), total)
		if len(users) == 3 {
			assert.Equal(t, "Bob", users[0].Name)    // age 25
			assert.Equal(t, "Diana", users[1].Name)  // age 28
			assert.Equal(t, "Alice", users[2].Name)  // age 30
		}
	})
}
