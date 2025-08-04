// Package modules provides domain models and interfaces for the mortgage calculator application.
package modules

import "time"

// MortgageRequest represents a mortgage calculation request.
type MortgageRequest struct {
	ObjectCost     int64           `json:"object_cost"`
	InitialPayment int64           `json:"initial_payment"`
	Months         int             `json:"months"`
	Program        MortgageProgram `json:"program"`
}

// MortgageProgram represents a mortgage program with different interest rates.
type MortgageProgram struct {
	Salary   bool `json:"salary"`   // программа для корпоративных клиентов (8%)
	Military bool `json:"military"` // военная ипотека (9%)
	Base     bool `json:"base"`     // базовая программа (10%)
}

// MortgageResult represents the result of a mortgage calculation.
type MortgageResult struct {
	ID         int64              `json:"id"`
	Params     MortgageParams     `json:"params"`
	Program    MortgageProgram    `json:"program"`
	Aggregates MortgageAggregates `json:"aggregates"`
}

// MortgageParams represents the parameters of a mortgage loan.
type MortgageParams struct {
	ObjectCost     int64 `json:"object_cost"`
	InitialPayment int64 `json:"initial_payment"`
	Months         int   `json:"months"`
}

// MortgageAggregates represents the calculated aggregates of a mortgage.
type MortgageAggregates struct {
	Rate            float64   `json:"rate"`              // годовая процентная ставка
	LoanSum         int64     `json:"loan_sum"`          // сумма кредита
	MonthlyPayment  int64     `json:"monthly_payment"`   // аннуитетный ежемесячный платеж
	Overpayment     int64     `json:"overpayment"`       // переплата за весь срок кредита
	LastPaymentDate time.Time `json:"last_payment_date"` // последняя дата платежа
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error string `json:"error"`
}
