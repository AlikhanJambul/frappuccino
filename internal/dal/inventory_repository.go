package dal

import (
	"database/sql"
	"errors"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"log/slog"
)

type InventoryRepository interface {
	Create(item models.InventoryItem) error
	GetAll() ([]models.InventoryItem, error)
	GetItem(id int) (models.InventoryItem, error)
	Update(item models.InventoryItem, id int) error
	Delete(id int) error
	Calculation(id int, quantity float64) bool
	ConsumptionOfIngredients(id int, quantity float64, plus bool) error
	IdExists(id int) bool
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

// GetItem retrieves a single inventory item by its ID from the database. Returns the item and an error if applicable.
func (i *inventoryRepo) GetItem(id int) (models.InventoryItem, error) {
	var item models.InventoryItem

	err := i.db.QueryRow("SELECT ingredient_id, name, quantity, unit FROM inventory WHERE ingredient_id = $1", id).Scan(
		&item.Id,
		&item.Name,
		&item.Quantity,
		&item.Unit,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return item, errorHandle.NotFoundID
	} else if err != nil {
		return item, err
	}

	return item, nil
}

func (i *inventoryRepo) Update(item models.InventoryItem, id int) error {
	_, err := i.db.Exec("UPDATE inventory SET name = $1, quantity = $2, unit = $3 WHERE ingredient_id = $4",
		item.Name,
		item.Quantity,
		item.Unit,
		id,
	)

	if err != nil {
		return err
	}

	slog.Info("The row has been updated")

	return nil
}

func (i *inventoryRepo) Delete(id int) error {
	_, err := i.db.Exec("DELETE FROM inventory WHERE ingredient_id = $1", id)

	if err != nil {
		return err
	}

	return nil
}

func (i *inventoryRepo) Calculation(id int, quantity float64) bool {
	return true
}

func (i *inventoryRepo) ConsumptionOfIngredients(id int, quantity float64, plus bool) error {
	return nil
}

func (i *inventoryRepo) IdExists(id int) bool {
	var exists bool
	err := i.db.QueryRow("SELECT EXISTS (SELECT 1 FROM inventory WHERE ingredient_id = $1)", id).Scan(&exists)

	if err != nil {
		return false
	}

	if !exists {
		return false
	}

	return true
}
