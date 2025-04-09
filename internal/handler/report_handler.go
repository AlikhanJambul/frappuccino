package handler

import (
	. "frappuccino/internal/handler/utils"
	"frappuccino/internal/service"
	"log/slog"
	"net/http"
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
