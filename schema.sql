-- Database schema for daily fuel reports
CREATE TABLE IF NOT EXISTS daily_reports (
    id SERIAL PRIMARY KEY,
    report_date DATE NOT NULL,
    fuel_cost NUMERIC(10,2) NOT NULL CHECK (fuel_cost >= 0),
    earnings NUMERIC(10,2) NOT NULL CHECK (earnings >= 0),
    other_expenses NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (other_expenses >= 0),
    profit NUMERIC(10,2) NOT NULL,
    fuel_percentage INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);