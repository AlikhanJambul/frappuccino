package dal

import (
	"database/sql"
	"errors"
	"fmt"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

type InventoryRepository interface {
	Create(item models.InventoryItem) error
	GetAll() ([]models.InventoryItem, error)
	GetItem(id int) (models.InventoryItem, error)
	Update(item models.InventoryItem, id int, changeQuantity float64, transactionType string) error
	Delete(id int) error
	Calculation(id int, quantity float64, inventoryItems []models.InventoryItem) bool
	ConsumptionOfIngredients(id int, quantity float64, plus bool, inventoryItems []models.InventoryItem) (models.InventoryUpdate, error)
	IdExists(id int) bool
	UpdateInventory(items []models.InventoryItem) error
	GetLeftovers(sortBy string, page, pageSize int) ([]models.InventoryItem, int, error)
}

type inventoryRepo struct {
	db               *sql.DB
	inventoryMap     []models.InventoryItem
	copyInventoryMap []models.InventoryItem
}

func NewInventoryRepository(db *sql.DB) InventoryRepository {
	var inventory []models.InventoryItem
	var copyInventoryMap []models.InventoryItem

	return &inventoryRepo{db: db, inventoryMap: inventory, copyInventoryMap: copyInventoryMap}
}

func (i *inventoryRepo) Create(item models.InventoryItem) error {
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}

	var ingredientID int

	err = tx.QueryRow(`
    INSERT INTO inventory (name, quantity, unit) 
    VALUES ($1, $2, $3) RETURNING ingredient_id
`, item.Name, item.Quantity, item.Unit).Scan(&ingredientID)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
    INSERT INTO inventory_transactions (inventory_id, quantity_change, transaction_type) 
    VALUES ($1, $2, 'initial_stock')
`, ingredientID, item.Quantity)

	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (i *inventoryRepo) GetAll() ([]models.InventoryItem, error) {
	rows, err := i.db.Query("SELECT ingredient_id, name, quantity, unit, created_at, updated_at FROM inventory")
	if err != nil {
		return nil, errorHandle.DbError
	}
	defer rows.Close()

	var items []models.InventoryItem

	for rows.Next() {
		var item models.InventoryItem

		if err := rows.Scan(&item.Id, &item.Name, &item.Quantity, &item.Unit, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, errorHandle.ErrorFormatJson
	}

	return items, nil
}

func (i *inventoryRepo) GetItem(id int) (models.InventoryItem, error) {
	var item models.InventoryItem

	err := i.db.QueryRow("SELECT ingredient_id, name, quantity, unit, created_at, updated_at FROM inventory WHERE ingredient_id = $1", id).Scan(
		&item.Id,
		&item.Name,
		&item.Quantity,
		&item.Unit,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return item, errorHandle.NotFoundID
	} else if err != nil {
		return item, err
	}

	return item, nil
}

func (i *inventoryRepo) Update(item models.InventoryItem, id int, changeQuantity float64, transactionType string) error {
	tx, err := i.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE inventory SET quantity = $1, updated_at = CURRENT_TIMESTAMP WHERE ingredient_id = $2",
		item.Quantity,
		id,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec("INSERT INTO inventory_transactions (inventory_id, quantity_change, transaction_type) VALUES ($1, $2, $3)", id, changeQuantity, transactionType)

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

func (i *inventoryRepo) Delete(id int) error {
	_, err := i.db.Exec("DELETE FROM inventory WHERE ingredient_id = $1", id)
	if err != nil {
		return err
	}

	return nil
}

func (i *inventoryRepo) Calculation(id int, quantity float64, inventoryItems []models.InventoryItem) bool {
	yes := false
	for _, item := range inventoryItems {
		if item.Id == id {
			yes = true
		}
	}

	if yes == false {
		return false
	}

	for item := range inventoryItems {
		if inventoryItems[item].Id == id {
			if inventoryItems[item].Quantity-quantity < 0 {
				return false
			}
			inventoryItems[item].Quantity -= quantity
		}
	}
	return true
}

func (i *inventoryRepo) ConsumptionOfIngredients(id int, quantity float64, plus bool, inventoryItems []models.InventoryItem) (models.InventoryUpdate, error) {
	updates := models.InventoryUpdate{}

	if plus == false {
		for item := range inventoryItems {
			if inventoryItems[item].Id == id {
				updates.IngredientID = inventoryItems[item].Id
				updates.Name = inventoryItems[item].Name
				updates.QuantityUsed = quantity
				updates.Remaining = inventoryItems[item].Quantity - quantity

				inventoryItems[item].Quantity = inventoryItems[item].Quantity - quantity
			}
		}
	} else {
		for item := range inventoryItems {
			if inventoryItems[item].Id == id {
				inventoryItems[item].Quantity += quantity
			}
		}
	}

	err := i.UpdateInventory(inventoryItems)

	if err != nil {
		return models.InventoryUpdate{}, err
	}

	return updates, nil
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

func (i *inventoryRepo) UpdateInventory(items []models.InventoryItem) error {
	for _, item := range items {
		_, err := i.db.Exec(`
			UPDATE inventory 
			SET quantity = $1, updated_at = CURRENT_TIMESTAMP 
			WHERE ingredient_id = $2`,
			item.Quantity, item.Id,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (i *inventoryRepo) GetLeftovers(sortBy string, page, pageSize int) ([]models.InventoryItem, int, error) {
	validSortColumns := map[string]string{
		"quantity": "quantity",
	}
	sortColumn, ok := validSortColumns[sortBy]
	if !ok {
		sortColumn = "quantity" // Default sorting by quantity
	}

	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
	 SELECT ingredient_id, name, quantity, unit FROM inventory 
	 ORDER BY %s DESC 
	 LIMIT $1 OFFSET $2
	`, sortColumn)

	rows, err := i.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.InventoryItem
	for rows.Next() {
		var item models.InventoryItem
		err := rows.Scan(&item.Id, &item.Name, &item.Quantity, &item.Unit)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	var totalCount int
	err = i.db.QueryRow("SELECT COUNT(*) FROM inventory").Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return items, totalCount, nil
}
