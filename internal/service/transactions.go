package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/naeimjr/daily-expense-tracker/internal/model"
	"github.com/naeimjr/daily-expense-tracker/internal/repository"
)

const (
	defaultPageSize = 20
	maximumPageSize = 100
	dateLayout      = "2006-01-02"
)

type TransactionInput struct {
	Kind        string    `json:"type"`
	AmountPaisa int64     `json:"amount_paisa"`
	Category    string    `json:"category"`
	Note        string    `json:"note"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type ListOptions struct {
	FromDate string
	ToDate   string
	Limit    int
	Offset   int
}

type Transactions struct {
	store    repository.TransactionStore
	location *time.Location
	now      func() time.Time
}

func NewTransactions(store repository.TransactionStore, location *time.Location) (*Transactions, error) {
	if store == nil {
		return nil, fmt.Errorf("transaction store is required")
	}
	if location == nil {
		location = time.UTC
	}
	return &Transactions{store: store, location: location, now: time.Now}, nil
}

func (s *Transactions) Create(ctx context.Context, userID int64, input TransactionInput) (model.Transaction, error) {
	cleaned, err := validateTransactionInput(input)
	if err != nil {
		return model.Transaction{}, err
	}
	now := s.now().UTC()
	occurredAt := input.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = now.In(s.location)
	}
	transaction := model.Transaction{
		UserID:      userID,
		Kind:        cleaned.Kind,
		AmountPaisa: cleaned.AmountPaisa,
		Currency:    model.CurrencyBDT,
		Category:    cleaned.Category,
		Note:        cleaned.Note,
		OccurredAt:  occurredAt.UTC(),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return s.store.CreateTransaction(ctx, transaction)
}

func (s *Transactions) Update(ctx context.Context, userID, transactionID int64, input TransactionInput) (model.Transaction, error) {
	cleaned, err := validateTransactionInput(input)
	if err != nil {
		return model.Transaction{}, err
	}
	// Fetch by both IDs first: a user cannot update another user's record.
	existing, err := s.store.GetTransaction(ctx, userID, transactionID)
	if err != nil {
		return model.Transaction{}, err
	}
	occurredAt := input.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = existing.OccurredAt
	}
	updated := model.Transaction{
		ID:          transactionID,
		UserID:      userID,
		Kind:        cleaned.Kind,
		AmountPaisa: cleaned.AmountPaisa,
		Currency:    model.CurrencyBDT,
		Category:    cleaned.Category,
		Note:        cleaned.Note,
		OccurredAt:  occurredAt.UTC(),
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   s.now().UTC(),
	}
	return s.store.UpdateTransaction(ctx, updated)
}

func (s *Transactions) Delete(ctx context.Context, userID, transactionID int64) error {
	return s.store.DeleteTransaction(ctx, userID, transactionID)
}

func (s *Transactions) Get(ctx context.Context, userID, transactionID int64) (model.Transaction, error) {
	return s.store.GetTransaction(ctx, userID, transactionID)
}

func (s *Transactions) List(ctx context.Context, userID int64, options ListOptions) ([]model.Transaction, int, int, error) {
	limit := options.Limit
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 1 || limit > maximumPageSize {
		return nil, 0, 0, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidInput, maximumPageSize)
	}
	if options.Offset < 0 {
		return nil, 0, 0, fmt.Errorf("%w: offset cannot be negative", ErrInvalidInput)
	}

	from, err := parseDateBound(options.FromDate, s.location, false)
	if err != nil {
		return nil, 0, 0, err
	}
	to, err := parseDateBound(options.ToDate, s.location, true)
	if err != nil {
		return nil, 0, 0, err
	}
	if from != nil && to != nil && !from.Before(*to) {
		return nil, 0, 0, fmt.Errorf("%w: from date must be on or before to date", ErrInvalidInput)
	}

	items, err := s.store.ListTransactions(ctx, userID, from, to, limit, options.Offset)
	if err != nil {
		return nil, 0, 0, err
	}
	return items, limit, options.Offset, nil
}

func (s *Transactions) Summary(ctx context.Context, userID int64, period, dateText string) (model.Summary, error) {
	period = strings.ToLower(strings.TrimSpace(period))
	if period == "" {
		period = "daily"
	}
	date, err := s.parseDate(dateText)
	if err != nil {
		return model.Summary{}, err
	}

	start := date
	var end time.Time
	switch period {
	case "daily":
		end = start.AddDate(0, 0, 1)
	case "weekly":
		// Weeks start on Monday in the configured application timezone.
		daysSinceMonday := (int(start.Weekday()) + 6) % 7
		start = start.AddDate(0, 0, -daysSinceMonday)
		end = start.AddDate(0, 0, 7)
	case "monthly":
		start = time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, s.location)
		end = start.AddDate(0, 1, 0)
	default:
		return model.Summary{}, fmt.Errorf("%w: period must be daily, weekly, or monthly", ErrInvalidInput)
	}

	income, expense, err := s.store.SumTransactions(ctx, userID, start, end)
	if err != nil {
		return model.Summary{}, err
	}
	return model.Summary{
		Period:            period,
		StartDate:         start.Format(dateLayout),
		EndDate:           end.AddDate(0, 0, -1).Format(dateLayout),
		Currency:          model.CurrencyBDT,
		TotalIncomePaisa:  income,
		TotalExpensePaisa: expense,
		BalancePaisa:      income - expense,
	}, nil
}

func (s *Transactions) parseDate(raw string) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		now := s.now().In(s.location)
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.location), nil
	}
	parsed, err := time.ParseInLocation(dateLayout, raw, s.location)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: date must use YYYY-MM-DD", ErrInvalidInput)
	}
	return parsed, nil
}

func parseDateBound(raw string, location *time.Location, exclusiveEnd bool) (*time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation(dateLayout, raw, location)
	if err != nil {
		return nil, fmt.Errorf("%w: dates must use YYYY-MM-DD", ErrInvalidInput)
	}
	if exclusiveEnd {
		parsed = parsed.AddDate(0, 0, 1)
	}
	return &parsed, nil
}

func validateTransactionInput(input TransactionInput) (TransactionInput, error) {
	input.Kind = strings.TrimSpace(strings.ToLower(input.Kind))
	if input.Kind != "income" && input.Kind != "expense" {
		return TransactionInput{}, fmt.Errorf("%w: type must be income or expense", ErrInvalidInput)
	}
	if input.AmountPaisa <= 0 {
		return TransactionInput{}, fmt.Errorf("%w: amount_paisa must be a positive integer", ErrInvalidInput)
	}
	input.Category = strings.TrimSpace(input.Category)
	if input.Category == "" || utf8.RuneCountInString(input.Category) > 40 {
		return TransactionInput{}, fmt.Errorf("%w: category must be 1 to 40 characters", ErrInvalidInput)
	}
	input.Note = strings.TrimSpace(input.Note)
	if utf8.RuneCountInString(input.Note) > 255 {
		return TransactionInput{}, fmt.Errorf("%w: note cannot exceed 255 characters", ErrInvalidInput)
	}
	return input, nil
}
