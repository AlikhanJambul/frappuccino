package dal

import (
	"database/sql"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"log/slog"
	"strconv"
)

type MenuRepository interface {
	Create(item models.MenuItem) error
	GetAll() ([]models.MenuItem, error)
	GetItem(id string) (models.MenuItem, error)
	Update(item models.MenuItem, id string) error
	Delete(id string) error
	ExistsByID(id string) bool
	MenuCalcuation(id string, quantity float64) error
	MenuConsumptionOfIngredients(id string, quantity float64, plus bool) error
	SumOfOrder(id string) (float64, error)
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
	slog.Info("Adding menu item to the table")

	_, err := m.db.Exec("INSERT INTO menu_items (name, desciption, price, ingridients) VALUES ($1, $2, $3, $4)", item.Name, item.Description, item.Price, item.Ingredients)
	if err != nil {
		return err
	}

	slog.Info("Menu item added to table")

	return nil
}

func (m *MenuRepo) GetAll() ([]models.MenuItem, error) {
	slog.Info("Get all menu items")
	rows, err := m.db.Query("SELECT product_id, name, desciption, price, ingridients FROM menu_items")
	if err != nil {
		return nil, errorHandle.DbError
	}
	defer rows.Close()
	var items []models.MenuItem

	for rows.Next() {
		var item models.MenuItem

		if err := rows.Scan(&item.Id, &item.Name, &item.Description, &item.Price, &item.Ingredients); err != nil {
			return nil, errorHandle.ErrorFormatJson
		}

		items = append(items, item)
	}
	slog.Info("All menu items added in struct")

	if err := rows.Err(); err != nil {
		return nil, errorHandle.ErrorFormatJson
	}

	return items, nil
}

func (m *MenuRepo) GetItem(id string) (models.MenuItem, error) {
	slog.Info("Get menu item:", id)
	id_int, err := strconv.Atoi(id)
	if err != nil {
		return models.MenuItem{}, err
	}
	row, err := m.db.Query("SELECT product_id, name, desciption, price, ingridients FROM menu_items WHERE product_id = $1", id_int)
	if err != nil {
		return models.MenuItem{}, errorHandle.DbError
	}
	defer row.Close()
	var item models.MenuItem

	if err := row.Scan(&item.Id, &item.Name, &item.Description, &item.Price, &item.Ingredients); err != nil {
		return models.MenuItem{}, errorHandle.ErrorFormatJson
	}
	slog.Info("Menu item added to struct")

	return item, nil
}

func (m *MenuRepo) Update(item models.MenuItem, id string) error {
	slog.Info("Update menu item:", id)
	id_int, conv_err := strconv.Atoi(id)
	if conv_err != nil {
		return conv_err
	}
	_, err := m.db.Exec("UPDATE menu_items SET name = $1, description = $2, price = $3, ingredients = $4 WHERE product_id = $5", item.Name, item.Description, item.Price, item.Ingredients, id_int)
	if err != nil {
		return err
	}

	slog.Info("Menu item updated in table")

	return nil
}

func (m *MenuRepo) Delete(id string) error {
	slog.Info("Delete menu item:", id)
	_, err := m.db.Exec("DELETE FROM menu_items WHERE product_id = $1", id)
	if err != nil {
		return err
	}

	slog.Info("Menu item deleted in table")
	return nil
}

func (m *MenuRepo) ExistsByID(id string) bool {
	slog.Info("Check if it exist")
	var exists bool
	id_int, conv_err := strconv.Atoi(id)
	if conv_err != nil {
		return false
	}
	err := m.db.QueryRow("SELECT 1 FROM menu_items WHERE product_id = $1 LIMIT 1", id_int).Scan(&exists)
	if err == sql.ErrNoRows {
		return false
	}
	return true
}

func (m *MenuRepo) MenuCalcuation(id string, quantity float64) error {
	return nil
}

func (m *MenuRepo) MenuConsumptionOfIngredients(id string, quantity float64, plus bool) error {
	return nil
}

func (m *MenuRepo) SumOfOrder(id string) (float64, error) {
	return 0, errorHandle.ItemIdExists
}
