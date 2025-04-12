package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"strings"
	"time"

	"github.com/lib/pq"
)

type ReportRepository interface {
	MostPopularItem() (string, error)
	SearchMenu(q string, minPrice, maxPrice int) (models.SearchResult, error)
	SearchOrder(q string, minPrice, maxPrice int) (models.SearchResult, error)
	GetOrderedItemsByDay(month string) (models.OrderItemReport, error)
	GetOrderedItemsByMonth(year int) (models.OrderItemReport, error)
}

type reportRepo struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &reportRepo{
		db: db,
	}
}

func (rp *reportRepo) MostPopularItem() (string, error) {
	var theMostPopularItem string

	err := rp.db.QueryRow(`
		SELECT mi.name AS dish_name
		FROM order_items oi
		JOIN menu_items mi ON oi.product_id = mi.product_id
		GROUP BY mi.name
		ORDER BY COUNT(*) DESC
		LIMIT 1;
	`).Scan(&theMostPopularItem)

	if err != nil {
		return "", err
	}

	return theMostPopularItem, nil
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

func (rp *reportRepo) GetOrderedItemsByDay(month string) (models.OrderItemReport, error) {
	if month == "" {
		return models.OrderItemReport{}, errorHandle.IncorrectMonth
	}

	monthInt, err := time.Parse("January", month)
	if err != nil {
		return models.OrderItemReport{}, fmt.Errorf("invalid month name: %w", err)
	}
	monthNumber := int(monthInt.Month())

	query := `
        SELECT EXTRACT(DAY FROM created_at) AS day, COUNT(*) 
        FROM orders 
        WHERE EXTRACT(MONTH FROM created_at) = $1        
        GROUP BY day
        ORDER BY day;
    `

	rows, err := rp.db.Query(query, monthNumber)
	if err != nil {
		return models.OrderItemReport{}, fmt.Errorf("ошибка выполнения запроса: %v", err)
	}
	defer rows.Close()

	orderedItems := make(map[string]int)
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return models.OrderItemReport{}, err
		}

		orderedItems[day] = count
	}
	result := models.OrderItemReport{
		Period:       "day",
		Month:        month,
		OrderedItems: orderedItems,
	}

	return result, nil
}

func (rp *reportRepo) GetOrderedItemsByMonth(year int) (models.OrderItemReport, error) {
	if year == 0 {
		return models.OrderItemReport{}, errorHandle.IncorrectYear
	}

	query := `
        SELECT TO_CHAR(created_at, 'Month') AS month, COUNT(*) 
        FROM orders 
        WHERE EXTRACT(YEAR FROM created_at) = $1
        GROUP BY month
        ORDER BY MIN(created_at);
    `

	rows, err := rp.db.Query(query, year)
	if err != nil {
		return models.OrderItemReport{}, err
	}
	defer rows.Close()

	orderedItems := make(map[string]int)
	for rows.Next() {
		var month string
		var count int
		if err := rows.Scan(&month, &count); err != nil {
			return models.OrderItemReport{}, err
		}

		orderedItems[month] = count
	}
	result := models.OrderItemReport{
		Period:       "month",
		Year:         strings.Trim(string(year), " "), // You can set the Year as needed
		OrderedItems: orderedItems,
	}

	return result, nil
}
