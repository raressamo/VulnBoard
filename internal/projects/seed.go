package projects

import (
	"fmt"
	"time"

	"github.com/raressamo/VulnBoard/internal/accounts"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type demoProject struct {
	owner, category, name, description, testURL, rules string
	publishedDaysAgo, startsInDays, endsInDays         int
	closed                                             bool
}

func Seed(db *gorm.DB) error {
	var existing int64
	if err := db.Unscoped().Model(&Project{}).Count(&existing).Error; err != nil {
		return fmt.Errorf("count projects: %w", err)
	}
	if existing > 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, demo := range demoProjects {
			if err := createDemoProject(tx, demo); err != nil {
				return fmt.Errorf("create project %s: %w", demo.name, err)
			}
		}
		return nil
	})
}

func createDemoProject(tx *gorm.DB, demo demoProject) error {
	var owner accounts.User
	if err := tx.Where("email = ?", demo.owner).Take(&owner).Error; err != nil {
		return err
	}
	category := Category{Name: demo.category}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&category).Error; err != nil {
		return err
	}
	if err := tx.Where("lower(name) = lower(?)", demo.category).Take(&category).Error; err != nil {
		return err
	}

	now := time.Now()
	project := Project{OwnerID: owner.ID, CategoryID: category.ID, Name: demo.name, Description: demo.description}
	project.TestURL = demo.testURL
	project.Rules = demo.rules
	project.AcceptsReports = !demo.closed
	project.TestingStartsOn = now.AddDate(0, 0, demo.startsInDays)
	project.TestingEndsOn = now.AddDate(0, 0, demo.endsInDays)
	project.CreatedAt = now.AddDate(0, 0, -demo.publishedDaysAgo)
	return tx.Create(&project).Error
}
