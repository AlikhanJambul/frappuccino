package service

import "frappuccino/internal/dal"

type ReportService interface {
	TotalSum() (float64, error)
	MostPopularItem() (string, error)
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
	var sum float64
	orders, err := rh.orderRepo.GetAll()
	if err != nil {
		return 0, err
	}
	for _, orderItem := range orders {
		for _, item := range orderItem.Items {
			priceItem, err := rh.menuRepo.SumOfOrder(item.ProductID)
			if err != nil {
				return 0, err
			}
			sum += priceItem * float64(item.Quantity)
		}
	}
	return sum, nil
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
