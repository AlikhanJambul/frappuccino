package dal

import (
	"database/sql"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"log/slog"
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
	slog.Info("Adding ingredients to the table")

	_, err := i.db.Exec("INSERT INTO inventory (name, quantity, unit) VALUES ($1, $2, $3)", item.Name, item.Quantity, item.Unit)
	if err != nil {
		return err
	}

	slog.Info("Data added to table")

	return nil
}

func (i *inventoryRepo) GetAll() ([]models.InventoryItem, error) {
	slog.Info("SELECT query from inventory table")
	rows, err := i.db.Query("SELECT ingredient_id, name, quantity, unit FROM inventory")
	if err != nil {
		return nil, errorHandle.DbError
	}
	defer rows.Close()

	var items []models.InventoryItem

	for rows.Next() {
		var item models.InventoryItem

		if err := rows.Scan(&item.Id, &item.Name, &item.Quantity, &item.Unit); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		items = append(items, item)
	}

	slog.Info("Data added in struct")

	if err := rows.Err(); err != nil {
		return nil, errorHandle.ErrorFormatJson
	}

	return items, nil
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
