package handler

import (
	"encoding/json"
	"fuel-consumption-calculator/internal/model"
	"fuel-consumption-calculator/internal/repository"
	"log"
	"net/http"
	"strconv"
	"time"
)

func CalculateHandler(repo *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.CalculateRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid JSON format")
			return
		}

		if err := validateRequest(&req); err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		profit := req.Earnings - req.FuelCost - req.OtherExpenses
		fuelPercentage := int((req.FuelCost / req.Earnings) * 100)

		var status, message string
		if profit >= 0 {
			status = "profit"
		} else {
			status = "loss"
		}

		if fuelPercentage > 60 {
			message = "Fuel cost was high today"
		} else {
			message = "Fuel cost was okay"
		}

		response := model.CalculateResponse{
			Profit:         int(profit),
			FuelPercentage: fuelPercentage,
			Status:         status,
			Message:        message,
		}

		report := model.DailyReport{
			ReportDate:     time.Now().UTC(),
			FuelCost:       req.FuelCost,
			Earnings:       req.Earnings,
			OtherExpenses:  req.OtherExpenses,
			Profit:         profit,
			FuelPercentage: fuelPercentage,
		}

		if err := repo.InsertDailyReport(r.Context(), report); err != nil {
			log.Printf("Failed to insert daily report: %v", err)
		}

		respondWithJSON(w, http.StatusOK, response)
	}
}

func ReportsHandler(repo *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		limit := 7
		if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil {
				limit = l
			}
		}

		reports, err := repo.GetRecentReports(ctx, limit)
		if err != nil {
			log.Printf("Failed to get recent reports: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to retrieve reports")
			return
		}

		summaries := make([]model.ReportSummary, len(reports))
		for i, report := range reports {
			summaries[i] = model.ReportSummary{
				Date:           report.ReportDate.Format("2006-01-02"),
				Profit:         report.Profit,
				FuelPercentage: report.FuelPercentage,
			}
		}

		respondWithJSON(w, http.StatusOK, summaries)
	}
}

func validateRequest(req *model.CalculateRequest) error {
	if req.FuelCost < 0 || req.Earnings < 0 {
		return &customError{message: "fuel_cost and earnings must be provided and >= 0"}
	}
	return nil
}

type customError struct {
	message string
}

func (e *customError) Error() string {
	return e.message
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, model.ErrorResponse{Error: message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}
