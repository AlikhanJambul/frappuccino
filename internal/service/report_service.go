package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"strconv"
	"strings"
)

type ReportService interface {
	TotalSum() (float64, error)
	MostPopularItem() (string, error)
	Search(q, filter, maxPrice, minPrice string) error
}

type reportService struct {
	reportRepo    dal.ReportRepository
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewReportService(reportRepo dal.ReportRepository, orderRepo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) ReportService {
	return &reportService{
		reportRepo:    reportRepo,
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (rh *reportService) TotalSum() (float64, error) {
	// var sum float64
	// orders, err := rh.orderRepo.GetAll()
	// if err != nil {
	// 	return 0, err
	// }
	// for _, orderItem := range orders {
	// 	for _, item := range orderItem.Items {
	// 		priceItem, err := rh.menuRepo.SumOfOrder(item.ProductID)
	// 		if err != nil {
	// 			return 0, err
	// 		}
	// 		sum += priceItem * float64(item.Quantity)
	// 	}
	// }
	return 0, nil
}

func (rh *reportService) MostPopularItem() (string, error) {
	// popularItem := GetPopularItem{
	// 	name:     "",
	// 	quantity: 0,
	// }
	// orders, err := rh.orderRepo.GetAll()
	// if err != nil {
	// 	return "", err
	// }
	// for _, order := range orders {
	// 	for _, item := range order.Items {
	// 		if item.Quantity > popularItem.quantity {
	// 			popularItem.name = item.ProductID
	// 			popularItem.quantity = item.Quantity
	// 		}
	// 	}
	// }
	return "", nil
}

func (rh *reportService) Search(q, filter, maxPrice, minPrice string) error {
	if q == "" {
		return errorHandle.EmptyQ
	}
	newQ := strings.Split(q, " ")

	var filters []string

	if filter != "" {
		filters = strings.Split(filter, ",")
	}

	for _, v := range filters {
		if v != "orders" || v != "menu" {
			return errorHandle.IncorrectFilter
		}
	}

	max, err := strconv.Atoi(maxPrice)
	if err != nil {
		return errorHandle.IncorrectPrice
	}

	min, err := strconv.Atoi(minPrice)
	if err != nil {
		return errorHandle.IncorrectPrice
	}

	fmt.Println(newQ, filters, max, min)

	return nil
}
