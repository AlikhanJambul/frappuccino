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

	var orderItemId int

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
