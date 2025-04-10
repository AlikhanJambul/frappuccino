package dal

import (
	"database/sql"
	"frappuccino/models"
)

type ReportRepository interface {
	Search(q, filters []string, minPrice, maxPrice int) (models.SearchResult, error)
}

type reportRepo struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepo{
		db: db,
	}
}

func (rp *reportRepo) Search(q, filters []string, minPrice, maxPrice int) (models.SearchResult, error) {
	return models.SearchResult{}, nil
}
