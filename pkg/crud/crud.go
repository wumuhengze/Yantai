package crud

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Filter defines query conditions for List operations.
type Filter struct {
	// Conditions is a map of field names to values for exact match.
	Conditions map[string]any

	// Like is a map of field names to patterns for LIKE queries.
	// The pattern should include % wildcards (e.g., "%john%").
	Like map[string]string

	// In is a map of field names to allowed values for IN queries.
	In map[string][]any

	// Gte / Lte are range filters. Key is field name, value is the threshold.
	Gte map[string]any
	Lte map[string]any

	// Order specifies the sort order (e.g., "created_at desc").
	Order string
}

// Page defines pagination parameters.
type Page struct {
	Page     int // 1-based page number
	PageSize int // number of items per page (max 100)
}

// DefaultPage returns a Page with reasonable defaults (page 1, size 20).
func DefaultPage() Page {
	return Page{Page: 1, PageSize: 20}
}

// Offset returns the calculated offset for SQL queries.
func (p Page) Offset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	return (p.Page - 1) * p.Limit()
}

// Limit returns the page size, capped at 100.
func (p Page) Limit() int {
	if p.PageSize < 1 {
		return 20
	}
	if p.PageSize > 100 {
		return 100
	}
	return p.PageSize
}

// Service provides generic CRUD operations for a GORM model type M.
type Service[M any] struct {
	db *gorm.DB
}

// New creates a CRUD service for the given model type M.
// M must be a GORM model (have a primary key field; typically gorm.Model embedded).
func New[M any](db *gorm.DB) *Service[M] {
	return &Service[M]{db: db}
}

// List retrieves a paginated list of records matching the filter.
// Returns the records slice, total count of matching records (ignoring pagination), and any error.
func (s *Service[M]) List(ctx context.Context, filter Filter, page Page) ([]M, int64, error) {
	var models []M
	var total int64

	query := s.db.WithContext(ctx).Model(new(M))

	// Apply exact match conditions
	for field, value := range filter.Conditions {
		query = query.Where(field, value)
	}

	// Apply LIKE conditions
	for field, pattern := range filter.Like {
		query = query.Where(fmt.Sprintf("%s LIKE ?", field), pattern)
	}

	// Apply IN conditions
	for field, values := range filter.In {
		query = query.Where(fmt.Sprintf("%s IN ?", field), values)
	}

	// Apply GTE (>=) range conditions
	for field, value := range filter.Gte {
		query = query.Where(fmt.Sprintf("%s >= ?", field), value)
	}

	// Apply LTE (<=) range conditions
	for field, value := range filter.Lte {
		query = query.Where(fmt.Sprintf("%s <= ?", field), value)
	}

	// Count total matching records before pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply ordering
	if filter.Order != "" {
		query = query.Order(filter.Order)
	}

	// Apply pagination
	query = query.Offset(page.Offset()).Limit(page.Limit())

	// Execute query
	if err := query.Find(&models).Error; err != nil {
		return nil, 0, err
	}

	return models, total, nil
}

// Get retrieves a single record by primary key.
// Returns nil, nil if the record is not found.
func (s *Service[M]) Get(ctx context.Context, id any) (*M, error) {
	var m M
	result := s.db.WithContext(ctx).First(&m, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &m, nil
}

// Create inserts a new record.
func (s *Service[M]) Create(ctx context.Context, entity *M) error {
	return s.db.WithContext(ctx).Create(entity).Error
}

// Update applies partial updates to the record identified by id.
// updates is a map of column names to new values.
// Returns gorm.ErrRecordNotFound if the record does not exist.
func (s *Service[M]) Update(ctx context.Context, id any, updates map[string]any) error {
	result := s.db.WithContext(ctx).Model(new(M)).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete removes a record by primary key.
// Returns gorm.ErrRecordNotFound if the record does not exist.
func (s *Service[M]) Delete(ctx context.Context, id any) error {
	result := s.db.WithContext(ctx).Delete(new(M), id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}


