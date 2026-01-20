package model

type CalculateResponse struct {
	Profit         int    `json:"profit"`
	FuelPercentage int    `json:"fuel_percentage"`
	Status         string `json:"status"`
	Message        string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
