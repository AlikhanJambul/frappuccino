package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/models"
	"github.com/lib/pq"
	"strings"
)

type ReportRepository interface {
	SearchMenu(q string, minPrice, maxPrice int) (models.SearchResult, error)
	SearchOrder(q string) (models.SearchResult, error)
}

type reportRepo struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepo{
		db: db,
	}
}

func (rp *reportRepo) SearchMenu(q string, minPrice, maxPrice int) (models.SearchResult, error) {
	words := strings.Fields(q)
	for i, word := range words {
		words[i] = "%" + word + "%"
	}

	query := `
		SELECT product_id, name, description, price
		FROM menu_items
		WHERE (name ILIKE ANY($1) OR description ILIKE ANY($1))
	`

	args := []interface{}{pq.Array(words)}
	argIndex := 2

	if minPrice != -123 && maxPrice != -123 {
		query += fmt.Sprintf(` AND price BETWEEN $%d AND $%d`, argIndex, argIndex+1)
		args = append(args, minPrice, maxPrice)
	} else if minPrice != -123 {
		query += fmt.Sprintf(` AND price >= $%d`, argIndex)
		args = append(args, minPrice)
	} else if maxPrice != -123 {
		query += fmt.Sprintf(` AND price <= $%d`, argIndex)
		args = append(args, maxPrice)
	}

	rows, err := rp.db.Query(query, args...)
	if err != nil {
		return models.SearchResult{}, err
	}

	type MenuItemType = struct {
		ID          int     `json:"product_id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
	}

	var result models.SearchResult

	for rows.Next() {
		var item MenuItemType
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price); err != nil {
			return models.SearchResult{}, err
		}

		result.TotalMatches++
		result.MenuItems = append(result.MenuItems, item)
	}
	defer rows.Close()

	return result, nil
}

func (rp *reportRepo) SearchOrder(q string) (models.SearchResult, error) {
	return models.SearchResult{}, nil
}
