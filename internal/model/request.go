package model

type CalculateRequest struct {
	FuelCost      float64 `json:"fuel_cost"`
	Earnings      float64 `json:"earnings"`
	OtherExpenses float64 `json:"other_expenses,omitempty"`
}
