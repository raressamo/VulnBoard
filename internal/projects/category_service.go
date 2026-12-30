package projects

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/raressamo/VulnBoard/internal/httpx"
)

const minCategoryLength = 2
const maxCategoryLength = 60

var errCategoryTaken = errors.New("category taken")
var errCategoryInUse = errors.New("category in use")

type categoryStore interface {
	list(ctx context.Context) ([]categoryUsage, error)
	find(ctx context.Context, id int64) (categoryUsage, error)
	create(ctx context.Context, category *Category) error
	rename(ctx context.Context, id int64, name string) error
	remove(ctx context.Context, id int64) error
}

type categoryService struct {
	categories categoryStore
}

func (s *categoryService) list(ctx context.Context) ([]categoryUsage, error) {
	return s.categories.list(ctx)
}

func (s *categoryService) find(ctx context.Context, id int64) (categoryUsage, error) {
	return s.categories.find(ctx, id)
}

func (s *categoryService) create(ctx context.Context, name string) (Category, error) {
	category := Category{Name: strings.TrimSpace(name)}
	if err := validateCategoryName(category.Name); err != nil {
		return Category{}, err
	}
	err := s.categories.create(ctx, &category)
	return category, categoryError(err)
}

func (s *categoryService) rename(ctx context.Context, id int64, name string) (Category, error) {
	category := Category{ID: id, Name: strings.TrimSpace(name)}
	if err := validateCategoryName(category.Name); err != nil {
		return Category{}, err
	}
	err := s.categories.rename(ctx, id, category.Name)
	return category, categoryError(err)
}

func (s *categoryService) remove(ctx context.Context, id int64) error {
	return categoryError(s.categories.remove(ctx, id))
}

func validateCategoryName(name string) error {
	length := utf8.RuneCountInString(name)
	if length < minCategoryLength || length > maxCategoryLength {
		message := fmt.Sprintf("Numele trebuie să aibă între %d și %d de caractere.", minCategoryLength, maxCategoryLength)
		return httpx.InvalidFields(map[string]string{"name": message})
	}
	if strings.ContainsFunc(name, isInvisible) {
		return httpx.InvalidFields(map[string]string{"name": "Numele conține caractere nepermise."})
	}
	return nil
}

func isInvisible(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf)
}

func categoryError(err error) error {
	switch {
	case errors.Is(err, errCategoryTaken):
		return httpx.Conflict("CATEGORY_TAKEN", "Există deja o categorie cu acest nume.")
	case errors.Is(err, errCategoryInUse):
		return httpx.Conflict("CATEGORY_IN_USE", "Categoria este folosită de proiecte și nu poate fi ștearsă.")
	}
	return err
}
