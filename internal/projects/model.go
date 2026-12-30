package projects

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID   int64
	Name string
}

type Project struct {
	ID              int64
	OwnerID         int64
	CategoryID      int64
	Name            string
	Description     string
	TestURL         string
	Rules           string
	AcceptsReports  bool
	TestingStartsOn time.Time
	TestingEndsOn   time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}
