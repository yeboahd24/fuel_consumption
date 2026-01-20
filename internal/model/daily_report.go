package model

import (
	"time"
)

type DailyReport struct {
	ID             int64
	ReportDate     time.Time
	FuelCost       float64
	Earnings       float64
	OtherExpenses  float64
	Profit         float64
	FuelPercentage int
	CreatedAt      time.Time
}

type ReportSummary struct {
	Date           string  `json:"date"`
	Profit         float64 `json:"profit"`
	FuelPercentage int     `json:"fuel_percentage"`
}
