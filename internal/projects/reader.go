package projects

import (
	"context"

	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/gorm"
)

type Reader struct {
	db *gorm.DB
}

func NewReader(db *gorm.DB) *Reader {
	return &Reader{db: db}
}

// TODO: citește proiectul din baza de date, inclusiv dacă este șters.
func (r *Reader) ProjectByID(ctx context.Context, id int64) (contracts.ProjectSummary, error) {
	return contracts.ProjectSummary{}, contracts.ErrNotFound
}
