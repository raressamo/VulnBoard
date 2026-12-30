package projects

import (
	"context"
	"errors"
	"fmt"

	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/gorm"
)

type categoryUsage struct {
	Category
	ProjectCount int64
}

type categoryRepository struct {
	db *gorm.DB
}

func (r *categoryRepository) list(ctx context.Context) ([]categoryUsage, error) {
	var categories []categoryUsage
	if err := r.withUsage(ctx).Order("lower(categories.name)").Scan(&categories).Error; err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return categories, nil
}

func (r *categoryRepository) find(ctx context.Context, id int64) (categoryUsage, error) {
	var category categoryUsage
	result := r.withUsage(ctx).Where("categories.id = ?", id).Scan(&category)
	if result.Error != nil {
		return categoryUsage{}, fmt.Errorf("find category: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return categoryUsage{}, contracts.ErrNotFound
	}
	return category, nil
}

func (r *categoryRepository) create(ctx context.Context, category *Category) error {
	return categoryResult(r.db.WithContext(ctx).Create(category))
}

func (r *categoryRepository) rename(ctx context.Context, id int64, name string) error {
	return categoryResult(r.db.WithContext(ctx).Model(&Category{}).Where("id = ?", id).Update("name", name))
}

func (r *categoryRepository) remove(ctx context.Context, id int64) error {
	return categoryResult(r.db.WithContext(ctx).Delete(&Category{}, id))
}

func (r *categoryRepository) withUsage(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("categories").
		Select("categories.id, categories.name, count(projects.id) AS project_count").
		Joins("LEFT JOIN projects ON projects.category_id = categories.id").
		Group("categories.id")
}

func categoryResult(result *gorm.DB) error {
	switch {
	case errors.Is(result.Error, gorm.ErrDuplicatedKey):
		return errCategoryTaken
	case errors.Is(result.Error, gorm.ErrForeignKeyViolated):
		return errCategoryInUse
	case result.Error != nil:
		return fmt.Errorf("change category: %w", result.Error)
	case result.RowsAffected == 0:
		return contracts.ErrNotFound
	}
	return nil
}
