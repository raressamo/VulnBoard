package app

import (
	"fmt"

	"github.com/raressamo/VulnBoard/internal/accounts"
	"github.com/raressamo/VulnBoard/internal/projects"
	"github.com/raressamo/VulnBoard/internal/reports"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	if err := accounts.Seed(db); err != nil {
		return fmt.Errorf("seed accounts: %w", err)
	}
	if err := projects.Seed(db); err != nil {
		return fmt.Errorf("seed projects: %w", err)
	}
	if err := reports.Seed(db); err != nil {
		return fmt.Errorf("seed reports: %w", err)
	}
	return nil
}
