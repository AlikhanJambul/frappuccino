package service

import (
	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"strconv"
	"time"
)

type OrderService interface {
	Create(order models.Order) error
	GetAll() ([]models.Order, error)
	GetItem(id string) (models.Order, error)
	Update(item models.Order, id string) error
	Delete(id string) error
	UpdateStatus(id string) error
	NumberOfOrderedItems(startDateStr, endDateStr string) (map[string]int, error)
}

type orderService struct {
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

type GetPopularItem struct {
	name     string
	quantity int
}

func NewOrderService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) OrderService {
	return &orderService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (o *orderService) Create(order models.Order) error {
	if order.CustomerName == "" || len(order.Items) == 0 {
		return errorHandle.ErrorFormatJson
	}
	for _, item := range order.Items {
		if item.Quantity <= 0 {
			return errorHandle.QuantityLessZero
		}
		if item.ProductID <= 0 {
			return errorHandle.ErrorFormatJson
		}
	}

	for _, items := range order.Items {
		if exists := o.menuRepo.ExistsByID(items.ProductID); !exists {
			return errorHandle.NotFoundID
		}
	}

	menuItems, err := o.menuRepo.GetAll()

	for _, item := range order.Items {
		err := o.menuRepo.MenuCalcuation(item.ProductID, float64(item.Quantity), menuItems)
		if err != nil {
			return err
		}
	}

	for _, item := range order.Items {
		err := o.menuRepo.MenuConsumptionOfIngredients(item.ProductID, float64(item.Quantity), false, menuItems)
		if err != nil {
			return err
		}
	}

	orderProducts := make(map[int]int)

	for _, item := range order.Items {
		orderProducts[item.ProductID] = item.Quantity
	}

	totalSum, err := o.menuRepo.SumOfOrder(orderProducts)
	if err != nil {
		return err
	}

	order.TotalAmount = totalSum

	err = o.orderRepo.Create(order)
	return err
}

func (o *orderService) GetAll() ([]models.Order, error) {
	result, err := o.orderRepo.GetAll()
	if err != nil {
		return nil, err
	}

	return result, err
}

func (o *orderService) GetItem(id string) (models.Order, error) {
	newId, err := strconv.Atoi(id)
	if err != nil {
		return models.Order{}, err
	}

	if newId <= 0 {
		return models.Order{}, errorHandle.ErrorFormatJson
	}

	if exists := o.orderRepo.ExistsOrder(newId); !exists {
		return models.Order{}, errorHandle.NotFoundID
	}

	result, err := o.orderRepo.GetItem(newId)
	if err != nil {
		return models.Order{}, err
	}

	return result, err
}

func (o *orderService) Update(order models.Order, id string) error {
	newId, err := strconv.Atoi(id)

	if exists := o.orderRepo.ExistsOrder(newId); !exists {
		return errorHandle.NotFoundID
	}

	if err != nil {
		return err
	}

	if order.CreatedAt != "" || newId <= 0 || order.Status != "" {
		return errorHandle.ErrorFormatJson
	}

	oldOrder, err := o.orderRepo.GetItem(newId)
	if err != nil {
		return err
	}

	if oldOrder.Status == "closed" {
		return errorHandle.StatusExists
	}

	if oldOrder.CustomerName != order.CustomerName {
		return errorHandle.ChangeName
	}

	menuItems, err := o.menuRepo.GetAll()
	if err != nil {
		return err
	}

	for _, items := range oldOrder.Items {
		err := o.menuRepo.MenuConsumptionOfIngredients(items.ProductID, float64(items.Quantity), true, menuItems)
		if err != nil {
			return err
		}
	}

	if order.CustomerName == "" || len(order.Items) == 0 {
		return errorHandle.ErrorFormatJson
	}

	for _, item := range order.Items {
		if item.Quantity <= 0 {
			return errorHandle.QuantityLessZero
		}

		if item.ProductID <= 0 {
			return errorHandle.ErrorFormatJson
		}

		if exists := o.menuRepo.ExistsByID(item.ProductID); !exists {
			return errorHandle.NotFoundID
		}

		err := o.menuRepo.MenuCalcuation(item.ProductID, float64(item.Quantity), menuItems)
		if err != nil {
			return err
		}
	}

	for _, item := range order.Items {
		err := o.menuRepo.MenuConsumptionOfIngredients(item.ProductID, float64(item.Quantity), false, menuItems)
		if err != nil {
			return err
		}
	}

	orderProducts := make(map[int]int)

	for _, item := range order.Items {
		orderProducts[item.ProductID] = item.Quantity
	}

	totalSum, err := o.menuRepo.SumOfOrder(orderProducts)
	if err != nil {
		return err
	}

	order.TotalAmount = totalSum

	err = o.orderRepo.Update(order, newId)

	return nil
}

func (o *orderService) Delete(id string) error {
	newId, err := strconv.Atoi(id)
	if err != nil {
		return err
	}

	if newId <= 0 {
		return errorHandle.ErrorFormatJson
	}

	if exists := o.orderRepo.ExistsOrder(newId); !exists {
		return errorHandle.NotFoundID
	}

	order, err := o.orderRepo.GetItem(newId)
	if err != nil {
		return err
	}

	if order.Status == "closed" {
		return errorHandle.DeleteOrder
	}

	err = o.orderRepo.Delete(newId)
	return nil
}

func (o *orderService) UpdateStatus(id string) error {
	newId, err := strconv.Atoi(id)
	if err != nil {
		return err
	}

	if newId <= 0 {
		return errorHandle.ErrorFormatJson
	}

	if exists := o.orderRepo.ExistsOrder(newId); !exists {
		return errorHandle.NotFoundID
	}

	err = o.orderRepo.UpdateStatus(newId)
	return err
}

func (o *orderService) NumberOfOrderedItems(startDateStr, endDateStr string) (map[string]int, error) {
	var startDate, endDate time.Time
	var err error

	if startDateStr != "" {
		startDate, err = time.Parse("02.01.2006", startDateStr)
		if err != nil {
			return nil, err
		}
	} else {
		startDate = time.Now().AddDate(0, 0, -30)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("02.01.2006", endDateStr)
		if err != nil {
			return nil, err
		}
	} else {
		endDate = time.Now()
	}

	orderItems, err := o.orderRepo.SelectOfOrderedItems(startDate, endDate)
	if err != nil {
		return nil, err
	}

	return orderItems, nil
}
