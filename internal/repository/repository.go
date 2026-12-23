package repository

import (
	"context"
	"time"

	"github.com/naeimjr/daily-expense-tracker/internal/model"
)

type UserStore interface {
	CreateUser(ctx context.Context, name, email, passwordHash string) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (model.User, error)
}

type TransactionStore interface {
	CreateTransaction(ctx context.Context, transaction model.Transaction) (model.Transaction, error)
	ListTransactions(ctx context.Context, userID int64, from, to *time.Time, limit, offset int) ([]model.Transaction, error)
	GetTransaction(ctx context.Context, userID, transactionID int64) (model.Transaction, error)
	UpdateTransaction(ctx context.Context, transaction model.Transaction) (model.Transaction, error)
	DeleteTransaction(ctx context.Context, userID, transactionID int64) error
	SumTransactions(ctx context.Context, userID int64, from, to time.Time) (incomePaisa, expensePaisa int64, err error)
}
