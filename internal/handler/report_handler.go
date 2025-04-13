package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	. "frappuccino/internal/handler/utils"
	"frappuccino/internal/service"
)

type ReportHandler struct {
	service service.ReportService
}

func NewReportHandler(service service.ReportService) *ReportHandler {
	return &ReportHandler{
		service: service,
	}
}

func (rh *ReportHandler) TotalSales(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	totalSum, err := rh.service.TotalSum()
	if err != nil {
		slog.Warn(err.Error())
		JsonWriter(w, 500, "", err)
		return
	}

	TotalSalesAndPopularItemResponse(w, 200, totalSum, "")
}

func (rh *ReportHandler) TheMostPopularItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	popularItem, err := rh.service.MostPopularItem()
	if err != nil {
		slog.Warn(err.Error())
		JsonWriter(w, 500, "", err)
		return
	}
	TotalSalesAndPopularItemResponse(w, 200, 0, popularItem)
}

func (rh *ReportHandler) Search(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	q := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")
	minPrice := r.URL.Query().Get("minPrice")
	maxPrice := r.URL.Query().Get("maxPrice")

	result, err := rh.service.Search(q, filter, maxPrice, minPrice)
	if err != nil {
		slog.Warn(err.Error())
		JsonWriter(w, 500, "", err)
		return
	}

	ResponseInJSON(w, 200, result)
}

func (rh *ReportHandler) orderedItemsByPeriod(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	month := r.URL.Query().Get("month")
	yearStr := r.URL.Query().Get("year")

	var year int
	var err error
	if yearStr != "" {
		year, err = strconv.Atoi(yearStr)
		if err != nil {
			http.Error(w, "неверный формат параметра year", http.StatusBadRequest)
			return
		}
	}

	result, err := rh.service.GetOrderedItemsByPeriod(period, month, year)
	if err != nil {
		slog.Warn(err.Error())
		JsonWriter(w, 500, "", err)
		return
	}
	ResponseInJSON(w, 200, result)
}

// GET /reports/search?q=chocolate cake&filter=menu,orders&minPrice=10
