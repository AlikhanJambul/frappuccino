package service

import (
	"frappuccino/internal/dal"
	"frappuccino/internal/errorHandle"
	"frappuccino/models"
	"strconv"
	"strings"
)

type ReportService interface {
	TotalSum() (float64, error)
	MostPopularItem() (string, error)
	Search(q, filter, maxPrice, minPrice string) (models.SearchResult, error)
	GetOrderedItemsByPeriod(period string, month string, year int) (models.OrderItemReport, error)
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

func (rh *reportService) Search(q, filter, maxPrice, minPrice string) (models.SearchResult, error) {
	if q == "" {
		return models.SearchResult{}, errorHandle.EmptyQ
	}

	var filters []string

	if filter != "" {
		filters = strings.Split(filter, ",")
	}

	// for _, v := range filters {
	// 	slog.Info(v)
	// 	if v != "orders" || v != "menu" {
	// 		return models.SearchResult{}, errorHandle.IncorrectFilter
	// 	}
	// }

	var maxPriceInt, minPriceInt int

	shouldValidateRange := true

	if minPrice != "" {
		var err error
		minPriceInt, err = strconv.Atoi(minPrice)
		if err != nil {
			return models.SearchResult{}, errorHandle.IncorrectPrice
		}
	} else {
		minPriceInt = -123
		shouldValidateRange = false
	}

	if maxPrice != "" {
		var err error
		maxPriceInt, err = strconv.Atoi(maxPrice)
		if err != nil {
			return models.SearchResult{}, errorHandle.IncorrectPrice
		}
	} else {
		maxPriceInt = -123
		shouldValidateRange = false
	}

	if shouldValidateRange {
		if minPriceInt < 0 || maxPriceInt <= 0 || minPriceInt > maxPriceInt {
			return models.SearchResult{}, errorHandle.IncorrectPrice
		}
	}

	var resultSearch models.SearchResult

	for _, filter := range filters {
		switch filter {
		case "menu":
			menuItemsSearch, err := rh.reportRepo.SearchMenu(q, minPriceInt, maxPriceInt)
			if err != nil {
				return models.SearchResult{}, err
			}

			resultSearch.TotalMatches += menuItemsSearch.TotalMatches
			resultSearch.MenuItems = append(resultSearch.MenuItems, menuItemsSearch.MenuItems...)
		case "orders":
			orderItemsSearch, err := rh.reportRepo.SearchOrder(q, minPriceInt, maxPriceInt)
			if err != nil {
				return models.SearchResult{}, err
			}

			resultSearch.TotalMatches += orderItemsSearch.TotalMatches
			resultSearch.Orders = append(resultSearch.Orders, orderItemsSearch.Orders...)
		}
	}

	return resultSearch, nil
}

func (rh *reportService) GetOrderedItemsByPeriod(period string, month string, year int) (models.OrderItemReport, error) {
	if period == "day" {
		result, err := rh.reportRepo.GetOrderedItemsByDay(month)
		if err != nil {
			return models.OrderItemReport{}, err
		}
		return result, nil
	} else if period == "month" {
		result, err := rh.reportRepo.GetOrderedItemsByMonth(year)
		if err != nil {
			return models.OrderItemReport{}, err
		}
		return result, nil
	}

	return models.OrderItemReport{}, errorHandle.IncorrectValue
}
