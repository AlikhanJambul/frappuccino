package dal

import (
	"database/sql"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

type InventoryRepository interface {
	Create(item models.InventoryItem) error
	GetAll() ([]models.InventoryItem, error)
	GetItem(id string) (models.InventoryItem, error)
	Update(item models.InventoryItem, id string) error
	Delete(id string) error
	Calculation(id string, quantity float64) bool
	ConsumptionOfIngredients(id string, quantity float64, plus bool) error
}

type inventoryRepo struct {
	// This is our db. You can use this for query.
	db *sql.DB
	// If you want to delete these arrays. You can do it (Did I write it right?)
	inventoryMap     []models.InventoryItem
	copyInventoryMap []models.InventoryItem
}

func NewInventoryRepository(db *sql.DB) InventoryRepository {
	var inventory []models.InventoryItem
	var copyInventoryMap []models.InventoryItem

	return &inventoryRepo{db: db, inventoryMap: inventory, copyInventoryMap: copyInventoryMap}
}

func (i *inventoryRepo) Create(item models.InventoryItem) error {
	return nil
}

func (i *inventoryRepo) GetAll() ([]models.InventoryItem, error) {
	return i.inventoryMap, nil
}

func (i *inventoryRepo) GetItem(id string) (models.InventoryItem, error) {
	var item models.InventoryItem
	return item, errorHandle.NotFoundID
}

func (i *inventoryRepo) Update(item models.InventoryItem, id string) error {

	return nil
}

func (i *inventoryRepo) Delete(id string) error {
	return nil
}

func (i *inventoryRepo) Calculation(id string, quantity float64) bool {

	return true
}

func (i *inventoryRepo) ConsumptionOfIngredients(id string, quantity float64, plus bool) error {

	return nil
}
