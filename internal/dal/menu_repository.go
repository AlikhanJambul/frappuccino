package dal

import (
	"database/sql"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"log/slog"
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
	rows, err := m.db.Exec("SELECT product_id, name, desciption, price, ingridients FROM menu_items")
	if err != nil {
		return nil, errorHandle.DbError
	}
	defer rows.Close()
	var items []models.MenuItem

	for rows.Next() {
		var item models.MenuItem

		if err := rows.Scan(&item.Id, &item.Name, &item.Description, &item.Price, &item.Price); err != nil {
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

func (m *MenuRepo) GetItem(id string) (models.MenuItem, error) {
	var item models.MenuItem
	return item, errorHandle.NotFoundID
}

func (m *MenuRepo) Update(item models.MenuItem, id string) error {
	return nil
}

func (m *MenuRepo) Delete(id string) error {
	return nil
}

func (m *MenuRepo) ExistsByID(id string) bool {
	return false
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
