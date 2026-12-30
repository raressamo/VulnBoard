package accounts

import (
	"errors"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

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

func TestUpdateRole(t *testing.T) {
	db := openTransaction(t)
	users := &repository{db: db}
	if err := db.Exec("UPDATE users SET role = 'member'").Error; err != nil {
		t.Fatal(err)
	}
	first := User{Name: "Unu", Email: "unu@repository.test", PasswordHash: "hash", Role: contracts.RoleAdmin}
	second := User{Name: "Doi", Email: "doi@repository.test", PasswordHash: "hash", Role: contracts.RoleMember}
	if err := errors.Join(users.create(t.Context(), &first), users.create(t.Context(), &second)); err != nil {
		t.Fatal(err)
	}

	if _, err := users.updateRole(t.Context(), first.ID, contracts.RoleMember); !errors.Is(err, errLastAdmin) {
		t.Errorf("last admin: got %v", err)
	}
	if _, err := users.updateRole(t.Context(), second.ID, contracts.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := users.updateRole(t.Context(), first.ID, contracts.RoleMember); err != nil {
		t.Errorf("one of two admins: got %v", err)
	}
	if user, err := users.findByID(t.Context(), first.ID); err != nil || user.Role != contracts.RoleMember {
		t.Errorf("got %+v, %v", user, err)
	}
	if _, err := users.updateRole(t.Context(), 0, contracts.RoleAdmin); !errors.Is(err, contracts.ErrNotFound) {
		t.Errorf("unknown user: got %v", err)
	}
}

func TestRepository(t *testing.T) {
	users := &repository{db: openTransaction(t)}
	created := User{Name: "Test", Email: "repository@vulnboard.test", PasswordHash: "hash", Role: contracts.RoleMember}
	if err := users.create(t.Context(), &created); err != nil {
		t.Fatal(err)
	}
	found, err := users.findByEmail(t.Context(), created.Email)
	if err != nil || found.ID != created.ID || found.PasswordHash != created.PasswordHash {
		t.Errorf("got %+v, %v", found, err)
	}
	if _, err := users.findByEmail(t.Context(), "nobody@vulnboard.test"); !errors.Is(err, contracts.ErrNotFound) {
		t.Errorf("unknown email: got %v", err)
	}
	duplicate := User{Name: "Alt test", Email: created.Email, PasswordHash: "hash", Role: contracts.RoleMember}
	if err := users.create(t.Context(), &duplicate); !errors.Is(err, errEmailTaken) {
		t.Errorf("duplicate email: got %v", err)
	}
}
