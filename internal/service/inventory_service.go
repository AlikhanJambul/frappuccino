package service

import (
	"strconv"

	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

type InventoryService interface {
	Create(item models.InventoryItem) error
	GetAll() ([]models.InventoryItem, error)
	GetItem(id string) (models.InventoryItem, error)
	Update(item models.InventoryItem, id string) error
	Delete(id string) error
	GetLeftovers(sortBy string, page, pageSize int) (map[string]interface{}, error)
}

type inventoryService struct {
	inventoryRepo dal.InventoryRepository
}

func NewInventoryService(inventoryRepo dal.InventoryRepository) InventoryService {
	return &inventoryService{
		inventoryRepo: inventoryRepo,
	}
}

func (i *inventoryService) Create(item models.InventoryItem) error {
	if item.Name == "" || item.Unit == "" {
		return errorHandle.ErrorFormatJson
	}

	if item.Unit != "g" && item.Unit != "ml" && item.Unit != "kg" && item.Unit != "liter" && item.Unit != "unit" {
		return errorHandle.ErrorFormatJson
	}

	if item.Quantity <= 0 {
		return errorHandle.QuantityLessZero
	}

	allItems, err := i.inventoryRepo.GetAll()
	if err != nil {
		return err
	}

	if len(allItems) > 0 {
		for _, ingredient := range allItems {
			if ingredient.Name == item.Name {
				return errorHandle.InventoryExists
			}
		}
	}

	err = i.inventoryRepo.Create(item)
	return err
}

func (i *inventoryService) GetAll() ([]models.InventoryItem, error) {
	items, err := i.inventoryRepo.GetAll()
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (i *inventoryService) GetItem(id string) (models.InventoryItem, error) {
	newId, ok := strconv.Atoi(id)
	if ok != nil {
		return models.InventoryItem{}, errorHandle.ErrorFormatJson
	}

	item, err := i.inventoryRepo.GetItem(newId)
	if err != nil {
		return item, err
	}

	return item, nil
}

func (i *inventoryService) Update(item models.InventoryItem, id string) error {
	newId, ok := strconv.Atoi(id)
	if ok != nil {
		return errorHandle.ErrorFormatJson
	}

	if item.Quantity <= 0 {
		return errorHandle.QuantityLessZero
	}

	if exists := i.inventoryRepo.IdExists(newId); !exists {
		return errorHandle.NotFoundID
	}

	ingredient, err := i.inventoryRepo.GetItem(newId)
	if err != nil {
		return err
	}

	var changeQuantity float64
	var transactionType string

	if ingredient.Quantity > item.Quantity {
		changeQuantity = (ingredient.Quantity - item.Quantity) * -1.0
		transactionType = "waste"
	} else if ingredient.Quantity < item.Quantity {
		changeQuantity = item.Quantity - ingredient.Quantity
		transactionType = "purchase"
	}

	err = i.inventoryRepo.Update(item, newId, changeQuantity, transactionType)
	return err
}

func (i *inventoryService) Delete(id string) error {
	newId, ok := strconv.Atoi(id)

	if ok != nil {
		return errorHandle.ErrorFormatJson
	}

	if exists := i.inventoryRepo.IdExists(newId); !exists {
		return errorHandle.NotFoundID
	}

	err := i.inventoryRepo.Delete(newId)
	return err
}

func (i *inventoryService) GetLeftovers(sortBy string, page, pageSize int) (map[string]interface{}, error) {
	if page < 1 {
		return nil, errorHandle.IncorrectPage
	}
	if pageSize < 1 {
		return nil, errorHandle.IncorrectPageSize
	}

	items, totalCount, err := i.inventoryRepo.GetLeftovers(sortBy, page, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := (totalCount + pageSize - 1) / pageSize
	hasNextPage := page < totalPages

	response := map[string]interface{}{
		"currentPage": page,
		"hasNextPage": hasNextPage,
		"pageSize":    pageSize,
		"totalPages":  totalPages,
		"data":        items,
	}
	return response, nil
}
