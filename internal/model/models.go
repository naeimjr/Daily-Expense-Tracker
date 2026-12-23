package model

import "time"

const CurrencyBDT = "BDT"

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Transaction struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"-"`
	Kind        string    `json:"type"`
	AmountPaisa int64     `json:"amount_paisa"`
	Currency    string    `json:"currency"`
	Category    string    `json:"category"`
	Note        string    `json:"note"`
	OccurredAt  time.Time `json:"occurred_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Summary struct {
	Period            string `json:"period"`
	StartDate         string `json:"start_date"`
	EndDate           string `json:"end_date"`
	Currency          string `json:"currency"`
	TotalIncomePaisa  int64  `json:"total_income_paisa"`
	TotalExpensePaisa int64  `json:"total_expense_paisa"`
	BalancePaisa      int64  `json:"balance_paisa"`
}
