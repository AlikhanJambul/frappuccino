package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/models"
	"strings"

	"github.com/lib/pq"
)

type ReportRepository interface {
	SearchMenu(q string, minPrice, maxPrice int) (models.SearchResult, error)
	SearchOrder(q string, minPrice, maxPrice int) (models.SearchResult, error)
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

func (rp *reportRepo) SearchOrder(q string, minPrice, maxPrice int) (models.SearchResult, error) {
	words := strings.Fields(q)
	for i, word := range words {
		words[i] = "%" + word + "%"
	}

	query := `
	SELECT o.order_id, o.customer_name, 
		   array_agg(m.name) AS items, 
		   o.total_amount AS total
	FROM orders o
	JOIN order_items oi ON o.order_id = oi.order_id
	JOIN menu_items m ON oi.product_id = m.product_id
	WHERE (o.customer_name ILIKE ANY($1) OR m.name ILIKE ANY($1))
	`

	args := []interface{}{pq.Array(words)}
	argIndex := 2

	if minPrice != -123 && maxPrice != -123 {
		query += fmt.Sprintf(` AND o.total_amount BETWEEN $2 AND $3`, argIndex, argIndex+1)
		args = append(args, minPrice, maxPrice)
	} else if minPrice != -123 {
		query += fmt.Sprintf(` AND o.total_amount >= $%d`, argIndex)
		args = append(args, minPrice)
	} else if maxPrice != -123 {
		query += fmt.Sprintf(` AND o.total_amount <= $%d`, argIndex)
		args = append(args, maxPrice)
	}

	query += ` GROUP BY o.order_id;`

	rows, err := rp.db.Query(query, args...)
	if err != nil {
		return models.SearchResult{}, err
	}
	defer rows.Close()

	var searchResult models.SearchResult

	type OrderType = struct {
		ID           int      `json:"order_id"`
		CustomerName string   `json:"customer_name"`
		Items        []string `json:"items"`
		Total        float64  `json:"total"`
	}

	for rows.Next() {
		var order OrderType
		if err := rows.Scan(&order.ID, &order.CustomerName, pq.Array(&order.Items), &order.Total); err != nil {
			return models.SearchResult{}, err
		}
		searchResult.Orders = append(searchResult.Orders, order)
		searchResult.TotalMatches++
	}

	return searchResult, nil
}
