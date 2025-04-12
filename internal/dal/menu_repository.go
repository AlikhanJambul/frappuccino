package dal

import (
	"database/sql"
	"errors"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"log/slog"
)

type MenuRepository interface {
	Create(item models.MenuItem) error
	GetAll() ([]models.MenuItem, error)
	GetItem(id int) (models.MenuItem, error)
	Update(item models.MenuItem, id int, oldPrice float64) error
	Delete(id int) error
	ExistsByID(id int) bool
	MenuCalcuation(id int, quantity float64, menuItems []models.MenuItem) ([]models.InventoryUpdate, error)
	MenuConsumptionOfIngredients(id int, quantity float64, plus bool, menuItems []models.MenuItem) error
	SumOfOrder(products_id map[int]int) (float64, error)
	// TotalSumOfOrders(orders models.Order, menu models.MenuItem) (float64, error)
}

type MenuRepo struct {
	db             *sql.DB
	menuMap        []models.MenuItem
	inventoryRepos InventoryRepository
}

func NewMenuRepository(db *sql.DB, inventoryRepos InventoryRepository) MenuRepository {
	var menu []models.MenuItem

	return &MenuRepo{db: db, menuMap: menu, inventoryRepos: inventoryRepos}
}

func (m *MenuRepo) Create(item models.MenuItem) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}

	var menuItemID int

	err = tx.QueryRow(`
        INSERT INTO menu_items (name, description, price) 
        VALUES ($1, $2, $3) 
        RETURNING product_id
    `, item.Name, item.Description, item.Price).Scan(&menuItemID)

	if err != nil {
		tx.Rollback()
		return err
	}

	for _, ingredient := range item.Ingredients {
		_, err := tx.Exec(`
            INSERT INTO menu_item_ingredients (menu_item_id, ingredient_id, quantity) 
            VALUES ($1, $2, $3)
        `, menuItemID, ingredient.IngredientID, ingredient.Quantity)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	slog.Info("Menu item and its ingredients added successfully")
	return nil
}

func (m *MenuRepo) GetAll() ([]models.MenuItem, error) {
	rows, err := m.db.Query(`
        SELECT product_id, name, description, price
        FROM menu_items
    `)
	if err != nil {
		return nil, errorHandle.DbError
	}

	defer rows.Close()

	var items []models.MenuItem

	for rows.Next() {
		var item models.MenuItem

		if err := rows.Scan(&item.Id, &item.Name, &item.Description, &item.Price); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		ingredientRows, err := m.db.Query(`
            SELECT i.ingredient_id, mi.quantity
            FROM menu_item_ingredients mi
            JOIN inventory i ON mi.ingredient_id = i.ingredient_id
            WHERE mi.menu_item_id = $1
        `, item.Id)
		if err != nil {
			return nil, errorHandle.DbError
		}

		defer ingredientRows.Close()

		var ingredients []models.MenuItemIngredient

		for ingredientRows.Next() {
			var ingredient models.MenuItemIngredient

			if err := ingredientRows.Scan(&ingredient.IngredientID, &ingredient.Quantity); err != nil {
				return nil, errorHandle.ErrorFormatJson
			}

			ingredients = append(ingredients, ingredient)
		}

		if err := ingredientRows.Err(); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		item.Ingredients = ingredients
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, errorHandle.ErrorFormatJson
	}

	return items, nil
}

func (m *MenuRepo) GetItem(id int) (models.MenuItem, error) {
	var item models.MenuItem

	err := m.db.QueryRow("SELECT product_id, name, description, price FROM menu_items WHERE product_id = $1", id).Scan(
		&item.Id,
		&item.Name,
		&item.Description,
		&item.Price,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return item, errorHandle.NotFoundID
	} else if err != nil {
		return item, err
	}

	ingredientRows, err := m.db.Query(`
            SELECT i.ingredient_id, mi.quantity
            FROM menu_item_ingredients mi
            JOIN inventory i ON mi.ingredient_id = i.ingredient_id
            WHERE mi.menu_item_id = $1
        `, item.Id)
	if err != nil {
		return models.MenuItem{}, errorHandle.DbError
	}

	defer ingredientRows.Close()

	var ingredients []models.MenuItemIngredient

	for ingredientRows.Next() {
		var ingredient models.MenuItemIngredient

		if err := ingredientRows.Scan(&ingredient.IngredientID, &ingredient.Quantity); err != nil {
			return models.MenuItem{}, errorHandle.ErrorFormatJson
		}

		ingredients = append(ingredients, ingredient)
	}

	if err := ingredientRows.Err(); err != nil {
		return models.MenuItem{}, errorHandle.ErrorFormatJson
	}

	item.Ingredients = ingredients

	return item, nil
}

func (m *MenuRepo) Update(item models.MenuItem, id int, oldPrice float64) error {
	tx, err := m.db.Begin()

	_, err = tx.Exec("UPDATE menu_items SET price = $1 WHERE product_id = $2",
		item.Price,
		id,
	)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("INSERT INTO price_history (menu_item_id, old_price, new_price) VALUES ($1, $2, $3)",
		id,
		oldPrice,
		item.Price,
	)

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

func (m *MenuRepo) Delete(id int) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM menu_items WHERE product_id = $1", id)

	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("DELETE FROM menu_item_ingredients WHERE menu_item_id = $1", id)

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

func (m *MenuRepo) ExistsByID(id int) bool {
	var exists bool

	err := m.db.QueryRow("SELECT EXISTS (SELECT 1 FROM menu_items WHERE product_id = $1)", id).Scan(&exists)
	if err != nil {
		return false
	}

	return exists
}

func (m *MenuRepo) MenuCalcuation(id int, quantity float64, menuItems []models.MenuItem) ([]models.InventoryUpdate, error) {
	inventoryItems, err := m.inventoryRepos.GetAll()
	if err != nil {
		return nil, errorHandle.DbError
	}

	allUpdates := []models.InventoryUpdate{}

	for _, itemMenu := range menuItems {
		if itemMenu.Id == id {
			for _, itemIng := range itemMenu.Ingredients {
				if yes := m.inventoryRepos.Calculation(itemIng.IngredientID, itemIng.Quantity*quantity, inventoryItems); !yes {
					return nil, errorHandle.Ingred
				}
			}
		}
	}

	inventoryItems, err = m.inventoryRepos.GetAll()
	if err != nil {
		return nil, errorHandle.DbError
	}

	for _, itemMenu := range menuItems {
		if itemMenu.Id == id {
			for _, itemIng := range itemMenu.Ingredients {
				if update, err := m.inventoryRepos.ConsumptionOfIngredients(itemIng.IngredientID, itemIng.Quantity*quantity, false, inventoryItems); err != nil {
					return nil, err
				} else {
					allUpdates = append(allUpdates, update)
				}
			}
		}
	}
	return allUpdates, nil
}

func (m *MenuRepo) MenuConsumptionOfIngredients(id int, quantity float64, plus bool, menuItems []models.MenuItem) error {
	inventoryItems, err := m.inventoryRepos.GetAll()
	if err != nil {
		return errorHandle.DbError
	}

	for _, itemMenu := range menuItems {
		if itemMenu.Id == id {
			for _, itemIng := range itemMenu.Ingredients {
				if _, err := m.inventoryRepos.ConsumptionOfIngredients(itemIng.IngredientID, itemIng.Quantity*quantity, plus, inventoryItems); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (m *MenuRepo) SumOfOrder(products_id map[int]int) (float64, error) {
	var sum float64

	for id, quantity := range products_id {
		var price float64

		err := m.db.QueryRow(`
			SELECT price
			FROM menu_items
			WHERE product_id = $1
		`, id).Scan(&price)
		if err != nil {
			return 0.0, err
		}

		sum += price * float64(quantity)
	}

	return sum, nil
}
