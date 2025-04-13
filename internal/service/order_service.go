package service

import (
	"fmt"
	"strconv"
	"time"

	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
)

type OrderService interface {
	Create(order models.Order) (int, [][]models.InventoryUpdate, float64, error)
	GetAll() ([]models.Order, error)
	GetItem(id string) (models.Order, error)
	Update(item models.Order, id string) error
	Delete(id string) error
	UpdateStatus(id string) error
	NumberOfOrderedItems(startDateStr, endDateStr string) (map[string]int, error)
	BatchProcess(orders models.BulkOrderRequest) (models.BulkOrderResponse, error)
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

func (o *orderService) Create(order models.Order) (int, [][]models.InventoryUpdate, float64, error) {
	if order.CustomerName == "" || len(order.Items) == 0 {
		return 0, nil, 0, errorHandle.ErrorFormatJson
	}
	for _, item := range order.Items {
		if item.Quantity <= 0 {
			return 0, nil, 0, errorHandle.QuantityLessZero
		}
		if item.ProductID <= 0 {
			return 0, nil, 0, errorHandle.ErrorFormatJson
		}
	}

	for _, items := range order.Items {
		if exists := o.menuRepo.ExistsByID(items.ProductID); !exists {
			return 0, nil, 0, errorHandle.NotFoundID
		}
	}

	menuItems, err := o.menuRepo.GetAll()

	allUpdates := make([][]models.InventoryUpdate, 0)

	for _, item := range order.Items {
		updates, err := o.menuRepo.MenuCalcuation(item.ProductID, float64(item.Quantity), menuItems)
		if err != nil {
			return 0, nil, 0, err
		}
		allUpdates = append(allUpdates, updates)
	}

	orderProducts := make(map[int]int)

	for _, item := range order.Items {
		orderProducts[item.ProductID] = item.Quantity
	}

	totalSum, err := o.menuRepo.SumOfOrder(orderProducts)
	if err != nil {
		return 0, nil, 0, err
	}

	order.TotalAmount = totalSum

	id, err := o.orderRepo.Create(order)
	return id, allUpdates, order.TotalAmount, err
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

		_, err := o.menuRepo.MenuCalcuation(item.ProductID, float64(item.Quantity), menuItems)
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

func (o *orderService) BatchProcess(orders models.BulkOrderRequest) (models.BulkOrderResponse, error) {
	result := models.BulkOrderResponse{
		ProcessedOrders: make([]models.ProcessedOrder, len(orders.Orders)),
	}
	count := 0

	fmt.Println()

	for _, order := range orders.Orders {
		id, updates, totalSum, err := o.Create(order)
		if err == errorHandle.Ingred {
			result.ProcessedOrders[count].ID = id
			result.ProcessedOrders[count].CustomerName = order.CustomerName
			result.ProcessedOrders[count].Status = "rejected"
			result.ProcessedOrders[count].Reason = "insufficient_inventory"
			result.Summary.Rejected++
			count++
			continue
		} else if err != nil {
			return models.BulkOrderResponse{}, err
		}

		result.Summary.Accepted++
		result.Summary.TotalOrders++
		result.Summary.TotalRevenue += totalSum
		result.ProcessedOrders[count].ID = id
		result.ProcessedOrders[count].CustomerName = order.CustomerName
		result.ProcessedOrders[count].Status = "accepted"
		result.ProcessedOrders[count].TotalAmount = totalSum

		for _, update := range updates {
			result.Summary.InventoryUpdates = append(result.Summary.InventoryUpdates, update...)
		}

		count++
	}
	return result, nil
}
