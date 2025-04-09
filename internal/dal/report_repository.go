package dal

import "database/sql"

type ReportRepository interface{}

type reportRepo struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepo{
		db: db,
	}
}
