package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/naeimjr/daily-expense-tracker/internal/model"
	"github.com/naeimjr/daily-expense-tracker/internal/repository"
	"github.com/naeimjr/daily-expense-tracker/internal/service"
)

func TestTransactionCRUDSummaryAndUserIsolation(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	user1, err := store.CreateUser(ctx, "Amina", "amina@example.com", "hash-one")
	if err != nil {
		t.Fatalf("create first user: %v", err)
	}
	user2, err := store.CreateUser(ctx, "Bilal", "bilal@example.com", "hash-two")
	if err != nil {
		t.Fatalf("create second user: %v", err)
	}
	location := time.FixedZone("BDT", 6*60*60)
	transactions, err := service.NewTransactions(store, location)
	if err != nil {
		t.Fatalf("create transactions service: %v", err)
	}

	monday := mustTime(t, "2026-11-09T00:15:00+06:00")
	tuesday := mustTime(t, "2026-11-10T18:45:00+06:00")
	sundayBefore := mustTime(t, "2026-11-08T23:30:00+06:00")

	income, err := transactions.Create(ctx, user1.ID, service.TransactionInput{
		Kind: "income", AmountPaisa: 500000, Category: "Salary", OccurredAt: monday,
	})
	if err != nil {
		t.Fatalf("create income: %v", err)
	}
	expense, err := transactions.Create(ctx, user1.ID, service.TransactionInput{
		Kind: "expense", AmountPaisa: 12550, Category: "Food", Note: "Lunch", OccurredAt: tuesday,
	})
	if err != nil {
		t.Fatalf("create expense: %v", err)
	}
	_, err = transactions.Create(ctx, user1.ID, service.TransactionInput{
		Kind: "expense", AmountPaisa: 900, Category: "Transport", OccurredAt: sundayBefore,
	})
	if err != nil {
		t.Fatalf("create prior-week expense: %v", err)
	}

	updated, err := transactions.Update(ctx, user1.ID, expense.ID, service.TransactionInput{
		Kind: "expense", AmountPaisa: 15000, Category: "Dining", Note: "Updated lunch",
	})
	if err != nil {
		t.Fatalf("update expense: %v", err)
	}
	if updated.AmountPaisa != 15000 || updated.Category != "Dining" || !updated.OccurredAt.Equal(expense.OccurredAt) {
		t.Fatalf("unexpected updated transaction: %#v", updated)
	}

	if _, err := transactions.Get(ctx, user2.ID, income.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("cross-user get error = %v, want ErrNotFound", err)
	}

	weekly, err := transactions.Summary(ctx, user1.ID, "weekly", "2026-11-12")
	if err != nil {
		t.Fatalf("weekly summary: %v", err)
	}
	if weekly.StartDate != "2026-11-09" || weekly.EndDate != "2026-11-15" {
		t.Fatalf("weekly range = %s to %s, want Nov 9 to Nov 15", weekly.StartDate, weekly.EndDate)
	}
	if weekly.TotalIncomePaisa != 500000 || weekly.TotalExpensePaisa != 15000 || weekly.BalancePaisa != 485000 {
		t.Fatalf("unexpected weekly totals: %#v", weekly)
	}

	monthly, err := transactions.Summary(ctx, user1.ID, "monthly", "2026-11-12")
	if err != nil {
		t.Fatalf("monthly summary: %v", err)
	}
	if monthly.StartDate != "2026-11-01" || monthly.EndDate != "2026-11-30" || monthly.TotalExpensePaisa != 15900 {
		t.Fatalf("unexpected monthly summary: %#v", monthly)
	}

	items, limit, offset, err := transactions.List(ctx, user1.ID, service.ListOptions{
		FromDate: "2026-11-10", ToDate: "2026-11-10", Limit: 10,
	})
	if err != nil {
		t.Fatalf("list one date: %v", err)
	}
	if len(items) != 1 || items[0].ID != expense.ID || limit != 10 || offset != 0 {
		t.Fatalf("unexpected filtered list: items=%#v limit=%d offset=%d", items, limit, offset)
	}

	if err := transactions.Delete(ctx, user1.ID, expense.ID); err != nil {
		t.Fatalf("delete expense: %v", err)
	}
	if _, err := transactions.Get(ctx, user1.ID, expense.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("get deleted transaction error = %v, want ErrNotFound", err)
	}
}

func TestTransactionInputAndDateValidation(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	user, err := store.CreateUser(ctx, "Amina", "amina@example.com", "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	transactions, err := service.NewTransactions(store, time.UTC)
	if err != nil {
		t.Fatalf("create transactions service: %v", err)
	}

	_, err = transactions.Create(ctx, user.ID, service.TransactionInput{
		Kind: "expense", AmountPaisa: 0, Category: "Food",
	})
	if !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("zero amount error = %v, want ErrInvalidInput", err)
	}
	_, _, _, err = transactions.List(ctx, user.ID, service.ListOptions{FromDate: "yesterday"})
	if !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("bad date error = %v, want ErrInvalidInput", err)
	}
	if _, err := transactions.Summary(ctx, user.ID, "yearly", "2026-11-01"); !errors.Is(err, service.ErrInvalidInput) {
		t.Fatalf("unknown period error = %v, want ErrInvalidInput", err)
	}
}

func TestCurrencyIsFixedToBDT(t *testing.T) {
	if model.CurrencyBDT != "BDT" {
		t.Fatalf("CurrencyBDT = %q, want BDT", model.CurrencyBDT)
	}
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}
