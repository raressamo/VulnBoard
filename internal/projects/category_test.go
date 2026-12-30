package projects

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/raressamo/VulnBoard/internal/accounts"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type memoryCategories struct {
	items []categoryUsage
	err   error
}

func (m *memoryCategories) list(context.Context) ([]categoryUsage, error) {
	return m.items, m.err
}

func (m *memoryCategories) find(_ context.Context, id int64) (categoryUsage, error) {
	if id > int64(len(m.items)) {
		return categoryUsage{}, contracts.ErrNotFound
	}
	return m.items[id-1], m.err
}

func (m *memoryCategories) create(_ context.Context, category *Category) error {
	category.ID = int64(len(m.items) + 1)
	m.items = append(m.items, categoryUsage{Category: *category})
	return m.err
}

func (m *memoryCategories) rename(_ context.Context, id int64, name string) error {
	m.items[id-1].Name = name
	return m.err
}

func (m *memoryCategories) remove(context.Context, int64) error {
	return m.err
}

func newCategoryRouter(role string) (http.Handler, *memoryCategories) {
	gin.SetMode(gin.TestMode)
	store := &memoryCategories{items: []categoryUsage{{Category: Category{ID: 1, Name: "API-uri"}, ProjectCount: 3}}}
	router := gin.New()
	api := router.Group("/api", func(c *gin.Context) {
		if role != "" {
			contracts.SetActor(c, contracts.Actor{UserID: 1, Role: role})
		}
	})
	registerCategories(api, &categoryHandler{service: &categoryService{categories: store}})
	return router, store
}

func requireResponse(t *testing.T, router http.Handler, method, path, body string, status int, content string) {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	if response.Code != status || !strings.Contains(response.Body.String(), content) {
		t.Errorf("%s %s %s: got %d %s, want %d with %s", method, path, body, response.Code, response.Body, status, content)
	}
}

func TestCategoryListIsPublic(t *testing.T) {
	router, store := newCategoryRouter("")
	requireResponse(t, router, http.MethodGet, "/api/categories", "", http.StatusOK, `{"data":[{"id":1,"name":"API-uri"}]}`)
	store.items = nil
	requireResponse(t, router, http.MethodGet, "/api/categories", "", http.StatusOK, `{"data":[]}`)
}

func TestOnlyAdminsManageCategories(t *testing.T) {
	routes := [][2]string{
		{http.MethodGet, "/api/admin/categories"},
		{http.MethodPost, "/api/admin/categories"},
		{http.MethodGet, "/api/admin/categories/1"},
		{http.MethodPatch, "/api/admin/categories/1"},
		{http.MethodDelete, "/api/admin/categories/1"},
	}
	guest, _ := newCategoryRouter("")
	member, store := newCategoryRouter(contracts.RoleMember)
	for _, route := range routes {
		requireResponse(t, guest, route[0], route[1], `{"name":"Alta"}`, http.StatusUnauthorized, "UNAUTHORIZED")
		requireResponse(t, member, route[0], route[1], `{"name":"Alta"}`, http.StatusForbidden, "FORBIDDEN")
	}
	if len(store.items) != 1 || store.items[0].Name != "API-uri" {
		t.Errorf("a member changed the categories: %+v", store.items)
	}
}

func TestAdminManagesCategories(t *testing.T) {
	router, store := newCategoryRouter(contracts.RoleAdmin)
	path := "/api/admin/categories"
	requireResponse(t, router, http.MethodGet, path, "", http.StatusOK, `[{"id":1,"name":"API-uri","project_count":3}]`)
	requireResponse(t, router, http.MethodPost, path, `{"name":"  Jocuri "}`, http.StatusCreated, `{"data":{"id":2,"name":"Jocuri"}}`)
	requireResponse(t, router, http.MethodPatch, path+"/2", `{"name":"Jocuri web"}`, http.StatusOK, `{"data":{"id":2,"name":"Jocuri web"}}`)
	requireResponse(t, router, http.MethodGet, path+"/2", "", http.StatusOK, `"name":"Jocuri web"`)
	requireResponse(t, router, http.MethodDelete, path+"/2", "", http.StatusNoContent, "")

	requireResponse(t, router, http.MethodGet, path+"/99", "", http.StatusNotFound, "NOT_FOUND")
	requireResponse(t, router, http.MethodGet, path+"/abc", "", http.StatusBadRequest, `"id":`)
	requireResponse(t, router, http.MethodPost, path, `{"name":`, http.StatusBadRequest, "INVALID_DATA")

	store.err = errCategoryTaken
	requireResponse(t, router, http.MethodPost, path, `{"name":"API-uri"}`, http.StatusConflict, "CATEGORY_TAKEN")
	requireResponse(t, router, http.MethodPatch, path+"/1", `{"name":"API-uri"}`, http.StatusConflict, "CATEGORY_TAKEN")
	store.err = errCategoryInUse
	requireResponse(t, router, http.MethodDelete, path+"/1", "", http.StatusConflict, "CATEGORY_IN_USE")
	store.err = errors.New("database is down")
	requireResponse(t, router, http.MethodGet, path, "", http.StatusInternalServerError, "INTERNAL_ERROR")
}

func TestCategoryNameLimits(t *testing.T) {
	names := map[string]bool{
		"AB": true, "A": false, "   ": false, "Web\nApp": false, "Web\u200bApp": false,
		strings.Repeat("ă", 60): true, strings.Repeat("ă", 61): false,
	}
	for name, accepted := range names {
		if err := validateCategoryName(strings.TrimSpace(name)); (err == nil) != accepted {
			t.Errorf("%q: got %v", name, err)
		}
	}
}

func openTransaction(t *testing.T) *gorm.DB {
	t.Helper()
	_ = godotenv.Load("../../.env")
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{TranslateError: true, Logger: logger.Discard})
	if err != nil {
		t.Skip("the database is not running")
	}
	transaction := db.Begin()
	t.Cleanup(func() { transaction.Rollback() })
	return transaction
}

func inSavepoint(db *gorm.DB, change func(*categoryRepository) error) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return change(&categoryRepository{db: tx})
	})
}

func TestCategoryRepository(t *testing.T) {
	db := openTransaction(t)
	ctx := t.Context()
	categories := &categoryRepository{db: db}
	used, unused := Category{Name: "Test folosit"}, Category{Name: "Test nefolosit"}
	owner := accounts.User{Name: "Test", Email: "categorii@repository.test", PasswordHash: "hash", Role: contracts.RoleMember}
	if err := errors.Join(categories.create(ctx, &used), categories.create(ctx, &unused), db.Create(&owner).Error); err != nil {
		t.Fatal(err)
	}
	project := Project{OwnerID: owner.ID, CategoryID: used.ID, Name: "Test", TestURL: "https://example.com"}
	project.TestingStartsOn = time.Now()
	project.TestingEndsOn = time.Now().AddDate(0, 0, 7)
	if err := db.Create(&project).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&project).Error; err != nil {
		t.Fatal(err)
	}

	duplicate := inSavepoint(db, func(r *categoryRepository) error { return r.create(ctx, &Category{Name: "TEST folosit"}) })
	if !errors.Is(duplicate, errCategoryTaken) {
		t.Errorf("duplicate name: got %v", duplicate)
	}
	inUse := inSavepoint(db, func(r *categoryRepository) error { return r.remove(ctx, used.ID) })
	if !errors.Is(inUse, errCategoryInUse) {
		t.Errorf("category of a deleted project: got %v", inUse)
	}
	if found, err := categories.find(ctx, used.ID); err != nil || found.ProjectCount != 1 {
		t.Errorf("got %+v, %v", found, err)
	}
	if err := categories.rename(ctx, unused.ID, "Test redenumit"); err != nil {
		t.Error(err)
	}
	if found, err := categories.find(ctx, unused.ID); err != nil || found.Name != "Test redenumit" || found.ProjectCount != 0 {
		t.Errorf("got %+v, %v", found, err)
	}
	if err := categories.remove(ctx, unused.ID); err != nil {
		t.Error(err)
	}
	_, findErr := categories.find(ctx, unused.ID)
	for name, err := range map[string]error{"find": findErr, "rename": categories.rename(ctx, unused.ID, "X"), "remove": categories.remove(ctx, unused.ID)} {
		if !errors.Is(err, contracts.ErrNotFound) {
			t.Errorf("%s after removal: got %v", name, err)
		}
	}
}

func TestSeedDoesNotDuplicateProjects(t *testing.T) {
	db := openTransaction(t)
	if err := errors.Join(db.Exec("DELETE FROM projects").Error, accounts.Seed(db), Seed(db), Seed(db)); err != nil {
		t.Fatal(err)
	}
	var open, closed int64
	db.Model(&Project{}).Where("accepts_reports").Count(&open)
	db.Model(&Project{}).Where("NOT accepts_reports").Count(&closed)
	if open == 0 || closed == 0 || open+closed != int64(len(demoProjects)) {
		t.Errorf("got %d open and %d closed projects", open, closed)
	}
}
