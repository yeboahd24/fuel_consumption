package repository

import (
	"context"
	"database/sql"
	"fmt"
	"fuel-consumption-calculator/internal/model"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) InsertDailyReport(ctx context.Context, report model.DailyReport) error {
	query := `
		INSERT INTO daily_reports 
		(report_date, fuel_cost, earnings, other_expenses, profit, fuel_percentage) 
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	result, err := r.db.ExecContext(ctx, query,
		report.ReportDate,
		report.FuelCost,
		report.Earnings,
		report.OtherExpenses,
		report.Profit,
		report.FuelPercentage,
	)
	if err != nil {
		return fmt.Errorf("failed to insert daily report: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	report.ID = id
	return nil
}

func (r *Repository) GetRecentReports(ctx context.Context, limit int) ([]model.DailyReport, error) {
	if limit <= 0 {
		limit = 7
	}

	query := `
		SELECT id, report_date, fuel_cost, earnings, other_expenses, profit, fuel_percentage, created_at
		FROM daily_reports 
		ORDER BY report_date DESC 
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent reports: %w", err)
	}
	defer rows.Close()

	var reports []model.DailyReport
	for rows.Next() {
		var report model.DailyReport
		err := rows.Scan(
			&report.ID,
			&report.ReportDate,
			&report.FuelCost,
			&report.Earnings,
			&report.OtherExpenses,
			&report.Profit,
			&report.FuelPercentage,
			&report.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan daily report: %w", err)
		}
		reports = append(reports, report)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating daily reports: %w", err)
	}

	return reports, nil
}
