package service

import (
	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"strconv"
)

type MenuService interface {
	Create(item models.MenuItem) error
	GetAll() ([]models.MenuItem, error)
	GetItem(id string) (models.MenuItem, error)
	Update(item models.MenuItem, id string) error
	Delete(id string) error
}

type menuService struct {
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewMenuService(menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) MenuService {
	return &menuService{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (m *menuService) Create(item models.MenuItem) error {
	if item.Name == "" || len(item.Ingredients) == 0 || item.Description == "" {
		return errorHandle.ErrorFormatJson
	}

	if item.Price <= 0 {
		return errorHandle.PriceLessZero
	}

	inventoryItems, err := m.inventoryRepo.GetAll()

	inventoryMap := make(map[int]models.InventoryItem)
	for _, inventoryItem := range inventoryItems {
		inventoryMap[inventoryItem.Id] = inventoryItem
	}

	for _, ingredient := range item.Ingredients {
		if _, exists := inventoryMap[ingredient.IngredientID]; !exists {
			return errorHandle.Ingred
		}
	}

	allItems, err := m.menuRepo.GetAll()
	if err != nil {
		return err
	}

	if len(allItems) > 0 {
		for _, menuItem := range allItems {
			if menuItem.Name == item.Name {
				return errorHandle.MenuExists
			}
		}
	}

	err = m.menuRepo.Create(item)

	if err != nil {
		return err
	}

	return nil
}

func (m *menuService) GetAll() ([]models.MenuItem, error) {
	result, err := m.menuRepo.GetAll()

	if err != nil {
		return nil, err
	}
	return result, err
}

func (m *menuService) GetItem(id string) (models.MenuItem, error) {
	newId, err := strconv.Atoi(id)

	if err != nil {
		return models.MenuItem{}, err
	}

	item, err := m.menuRepo.GetItem(newId)
	if err != nil {
		return models.MenuItem{}, err
	}
	return item, err
}

func (m *menuService) Update(item models.MenuItem, id string) error {
	if item.Name == "" || len(item.Ingredients) == 0 || item.Description == "" {
		return errorHandle.ErrorFormatJson
	}
	if item.Price <= 0 {
		return errorHandle.PriceLessZero
	}

	newId, err := strconv.Atoi(id)

	if err != nil {
		return err
	}

	exists := m.menuRepo.ExistsByID(newId)

	if !exists {
		return errorHandle.NotFoundID
	}

	oldItem, err := m.menuRepo.GetItem(newId)

	if err != nil {
		return err
	}

	err = m.menuRepo.Update(item, newId, oldItem.Price)
	return err
}

func (m *menuService) Delete(id string) error {
	newId, err := strconv.Atoi(id)
	if err != nil {
		return err
	}

	exists := m.menuRepo.ExistsByID(newId)

	if !exists {
		return errorHandle.NotFoundID
	}

	newId, err = strconv.Atoi(id)

	if err != nil {
		return err
	}

	err = m.menuRepo.Delete(newId)

	return err
}
