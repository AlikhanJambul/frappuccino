package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

var (
	Directory string
	TotalSum  uint
	counter   int // Глобальный счётчик

)

type OrderRepository interface {
	Create(order models.Order) error
	GetAll() ([]models.Order, error)
	GetItem(id string) (models.Order, error)
	Update(order models.Order, id string) error
	Delete(id string) error
	UpdateStatus(id string) error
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

func (o *OrderRepo) Create(order models.Order) error {
	tx, err := o.db.Begin()
	if err != nil {
		return err
	}

	var orderID int
	err = tx.QueryRow(`
		INSERT INTO orders (customer_name, total_amount) 
		VALUES ($1, $2) RETURNING order_id`, order.CustomerName, 0.0).Scan(&orderID)
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, item := range order.Items {
		_, err := tx.Exec(`
			INSERT INTO order_items (order_id, product_id, quantity) 
			VALUES ($1, $2, $3)`, orderID, item.ProductID, item.Quantity)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	_, err = tx.Exec(`
		INSERT INTO order_status_history (order_id, status) 
		VALUES ($1, 'pending')`, orderID)
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

func (o *OrderRepo) GetAll() ([]models.Order, error) {
	if len(o.orderMap) == 0 {
		return nil, errorHandle.EmptyFile
	}
	return o.orderMap, nil
}

func (o *OrderRepo) GetItem(id string) (models.Order, error) {
	return models.Order{}, errorHandle.NotFoundID
}

func (o *OrderRepo) Update(order models.Order, id string) error {
	return nil
}

func (o *OrderRepo) Delete(id string) error {
	return nil
}

func (o *OrderRepo) UpdateStatus(id string) error {
	return nil
}

func GenerateOrderCode() string {
	counter++ // Увеличиваем счётчик
	return fmt.Sprintf("order%d", counter)
}

func CheckId(id string, orders []models.Order) bool {
	return false
}
