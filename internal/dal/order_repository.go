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

/*CREATE TABLE order_items (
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
	// Begin a new transaction
	tx, err := o.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // ГПТ говорит лучше вставить

	// Insert into orders table and get the generated order_id
	var orderId int
	err = tx.QueryRow(`
        INSERT INTO orders (customer_name, total_amount, status)
        VALUES ($1, $2, $3)
        RETURNING order_id
    `, order.CustomerName, order.TotalAmount, order.Status).Scan(&orderId)
	if err != nil {
		return err
	}

	// Loop through the order items and insert each one
	for _, item := range order.Items {
		var orderItemId int
		err = tx.QueryRow(`
            INSERT INTO order_items (order_id, product_id, quantity, custom_option, warnings)
            VALUES ($1, $2, $3, $4, $5)
            RETURNING id
        `, orderId, item.ProductID, item.Quantity, item.CustomOptions, item.Warnings).Scan(&orderItemId)
		if err != nil {
			return err
		}
	}

	// If everything is successful, commit the transaction
	err = tx.Commit()
	if err != nil {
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
