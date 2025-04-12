package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"time"
)

var (
	Directory string
	TotalSum  uint
	counter   int // Глобальный счётчик

)

type OrderRepository interface {
	Create(order models.Order) (int, error)
	GetAll() ([]models.Order, error)
	GetItem(id int) (models.Order, error)
	Update(order models.Order, id int) error
	Delete(id int) error
	UpdateStatus(id int) error
	ExistsOrder(id int) bool
	SelectOfOrderedItems(startDate, endDate time.Time) (map[string]int, error)
}

/*
CREATE TABLE order_items (

	id SERIAL PRIMARY KEY,
	order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
	product_id INTEGER REFERENCES menu_items(product_id) ON DELETE CASCADE,
	quantity INTEGER NOT NULL,
	custom_option JSONB,
	warnings TEXT[]

);
*/
type OrderRepo struct {
	db       *sql.DB
	orderMap []models.Order
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	var order []models.Order

	return &OrderRepo{db: db, orderMap: order}
}

func (o *OrderRepo) Create(order models.Order) (int, error) {
	tx, err := o.db.Begin()
	if err != nil {
		return 0, err
	}

	var orderID int
	err = tx.QueryRow(`
		INSERT INTO orders (customer_name, total_amount) 
		VALUES ($1, $2) RETURNING order_id`, order.CustomerName, order.TotalAmount).Scan(&orderID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	for _, item := range order.Items {
		_, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, quantity) 
			VALUES ($1, $2, $3)`, orderID, item.ProductID, item.Quantity)
		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	_, err = tx.Exec(`
		INSERT INTO order_status_history (order_id, status) 
		VALUES ($1, 'pending')`, orderID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	return orderID, nil
}

func (o *OrderRepo) GetAll() ([]models.Order, error) {
	rows, err := o.db.Query(`
        SELECT order_id, total_amount, customer_name, status, created_at, updated_at
        FROM orders
    `)
	if err != nil {
		return nil, errorHandle.DbError
	}

	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order

		if err := rows.Scan(&order.Id, &order.TotalAmount, &order.CustomerName, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		orderItemRows, err := o.db.Query(`
            SELECT oi.product_id, oi.quantity
            FROM order_items oi
            JOIN orders o ON oi.order_id = o.order_id
            WHERE oi.order_id = $1
        `, order.Id)
		if err != nil {
			return nil, errorHandle.DbError
		}

		defer orderItemRows.Close()

		var orderItems []models.OrderItem

		for orderItemRows.Next() {
			var orderItem models.OrderItem

			if err := orderItemRows.Scan(&orderItem.ProductID, &orderItem.Quantity); err != nil {
				return nil, errorHandle.ErrorFormatJson
			}

			orderItems = append(orderItems, orderItem)
		}

		if err := orderItemRows.Err(); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		order.Items = orderItems
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, errorHandle.ErrorFormatJson
	}

	return orders, nil
}

func (o *OrderRepo) GetItem(id int) (models.Order, error) {
	var order models.Order

	err := o.db.QueryRow(`
        SELECT total_amount, customer_name, status, created_at, updated_at
        FROM orders 
        WHERE order_id = $1
    `, id).Scan(&order.TotalAmount, &order.CustomerName, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return models.Order{}, errorHandle.DbError
	}

	orderItemRows, err := o.db.Query(`
        SELECT oi.product_id, oi.quantity
        FROM order_items oi
        JOIN orders o ON oi.order_id = o.order_id
        WHERE oi.order_id = $1
	`, id)
	if err != nil {
		return models.Order{}, errorHandle.DbError
	}

	defer orderItemRows.Close()

	var orderItems []models.OrderItem

	for orderItemRows.Next() {
		var orderItem models.OrderItem

		if err := orderItemRows.Scan(&orderItem.ProductID, &orderItem.Quantity); err != nil {
			return models.Order{}, errorHandle.ErrorFormatJson
		}

		orderItems = append(orderItems, orderItem)
	}

	if err := orderItemRows.Err(); err != nil {
		return models.Order{}, errorHandle.ErrorFormatJson
	}

	order.Items = orderItems

	return order, nil
}

func (o *OrderRepo) Update(order models.Order, id int) error {
	tx, err := o.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		DELETE FROM order_items 
		WHERE order_id = $1
`, id)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
		UPDATE orders
		SET updated_at = CURRENT_TIMESTAMP, total_amount = $1
`, order.TotalAmount)

	if err != nil {
		tx.Rollback()
		return err
	}

	for _, item := range order.Items {
		_, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, quantity) 
			VALUES ($1, $2, $3)`, id, item.ProductID, item.Quantity)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	err = tx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (o *OrderRepo) Delete(id int) error {
	tx, err := o.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		DELETE FROM orders
		WHERE order_id = $1
`, id)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
		DELETE FROM order_items
		WHERE order_id = $1
`, id)

	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (o *OrderRepo) UpdateStatus(id int) error {
	tx, err := o.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE orders
		SET status = 'closed'
		WHERE order_id = $1
`, id)

	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (o *OrderRepo) ExistsOrder(id int) bool {
	var exists bool

	err := o.db.QueryRow("SELECT EXISTS (SELECT 1 FROM orders WHERE order_id = $1)", id).Scan(&exists)
	if err != nil {
		return false
	}

	return exists
}

func (o *OrderRepo) SelectOfOrderedItems(startDate, endDate time.Time) (map[string]int, error) {
	query := `
		SELECT mi.name, SUM(oi.quantity) 
		FROM order_items oi
		JOIN menu_items mi ON oi.product_id = mi.product_id
		JOIN orders o ON oi.order_id = o.order_id
		WHERE o.created_at BETWEEN $1 AND $2
		GROUP BY mi.name;
	`

	rows, err := o.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, errorHandle.DbError
	}

	orderedItems := make(map[string]int)

	for rows.Next() {
		var name string
		var quantity int

		if err := rows.Scan(&name, &quantity); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		orderedItems[name] = quantity

	}

	return orderedItems, nil
}

func GenerateOrderCode() string {
	counter++ // Увеличиваем счётчик
	return fmt.Sprintf("order%d", counter)
}

func CheckId(id string, orders []models.Order) bool {
	return false
}
