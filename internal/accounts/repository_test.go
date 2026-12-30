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
