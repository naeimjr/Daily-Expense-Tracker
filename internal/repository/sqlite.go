package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/naeimjr/daily-expense-tracker/internal/model"
	"github.com/naeimjr/daily-expense-tracker/migrations"
)

var (
	ErrNotFound    = errors.New("record not found")
	ErrEmailExists = errors.New("email already registered")
)

type SQLiteStore struct {
	db *sql.DB
}

func Open(ctx context.Context, dbPath string) (*SQLiteStore, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, errors.New("database path is required")
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		if dir := filepath.Dir(dbPath); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	// A single connection keeps SQLite PRAGMA settings consistent and makes
	// in-memory databases behave predictably in tests.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	store := &SQLiteStore{db: db}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping SQLite database: %w", err)
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		if err := os.Chmod(dbPath, 0o600); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("restrict database file permissions: %w", err)
		}
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable SQLite foreign keys: %w", err)
	}

	schema, err := migrations.FS.ReadFile("001_init.sql")
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("read initial migration: %w", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("begin initial migration: %w", err)
	}
	for _, statement := range strings.Split(string(schema), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			_ = tx.Rollback()
			_ = db.Close()
			return nil, fmt.Errorf("apply initial migration: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("commit initial migration: %w", err)
	}

	return store, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) CreateUser(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO users (name, email, password_hash, created_at_ms)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(email) DO NOTHING`,
		name, email, passwordHash, now.UnixMilli(),
	)
	if err != nil {
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return model.User{}, fmt.Errorf("check inserted user: %w", err)
	}
	if rows == 0 {
		return model.User{}, ErrEmailExists
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("read user ID: %w", err)
	}
	return model.User{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now}, nil
}

func (s *SQLiteStore) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	var createdAtMS int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at_ms
		 FROM users WHERE email = ?`, email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &createdAtMS)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by email: %w", err)
	}
	user.CreatedAt = time.UnixMilli(createdAtMS).UTC()
	return user, nil
}

func (s *SQLiteStore) CreateTransaction(ctx context.Context, transaction model.Transaction) (model.Transaction, error) {
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO transactions
		 (user_id, kind, amount_paisa, currency, category, note, occurred_at_ms, created_at_ms, updated_at_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		transaction.UserID,
		transaction.Kind,
		transaction.AmountPaisa,
		transaction.Currency,
		transaction.Category,
		transaction.Note,
		transaction.OccurredAt.UTC().UnixMilli(),
		transaction.CreatedAt.UTC().UnixMilli(),
		transaction.UpdatedAt.UTC().UnixMilli(),
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.Transaction{}, fmt.Errorf("read transaction ID: %w", err)
	}
	transaction.ID = id
	transaction.OccurredAt = transaction.OccurredAt.UTC()
	transaction.CreatedAt = transaction.CreatedAt.UTC()
	transaction.UpdatedAt = transaction.UpdatedAt.UTC()
	return transaction, nil
}

func (s *SQLiteStore) ListTransactions(ctx context.Context, userID int64, from, to *time.Time, limit, offset int) ([]model.Transaction, error) {
	query := `SELECT id, user_id, kind, amount_paisa, currency, category, note,
		occurred_at_ms, created_at_ms, updated_at_ms
		FROM transactions WHERE user_id = ?`
	args := []any{userID}
	if from != nil {
		query += ` AND occurred_at_ms >= ?`
		args = append(args, from.UTC().UnixMilli())
	}
	if to != nil {
		query += ` AND occurred_at_ms < ?`
		args = append(args, to.UTC().UnixMilli())
	}
	query += ` ORDER BY occurred_at_ms DESC, id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	transactions := make([]model.Transaction, 0)
	for rows.Next() {
		transaction, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return transactions, nil
}

func (s *SQLiteStore) GetTransaction(ctx context.Context, userID, transactionID int64) (model.Transaction, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, kind, amount_paisa, currency, category, note,
		 occurred_at_ms, created_at_ms, updated_at_ms
		 FROM transactions WHERE user_id = ? AND id = ?`, userID, transactionID,
	)
	transaction, err := scanTransaction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Transaction{}, ErrNotFound
	}
	if err != nil {
		return model.Transaction{}, fmt.Errorf("get transaction: %w", err)
	}
	return transaction, nil
}

func (s *SQLiteStore) UpdateTransaction(ctx context.Context, transaction model.Transaction) (model.Transaction, error) {
	result, err := s.db.ExecContext(ctx,
		`UPDATE transactions
		 SET kind = ?, amount_paisa = ?, category = ?, note = ?, occurred_at_ms = ?, updated_at_ms = ?
		 WHERE user_id = ? AND id = ?`,
		transaction.Kind,
		transaction.AmountPaisa,
		transaction.Category,
		transaction.Note,
		transaction.OccurredAt.UTC().UnixMilli(),
		transaction.UpdatedAt.UTC().UnixMilli(),
		transaction.UserID,
		transaction.ID,
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("update transaction: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return model.Transaction{}, fmt.Errorf("check updated transaction: %w", err)
	}
	if rows == 0 {
		return model.Transaction{}, ErrNotFound
	}
	return s.GetTransaction(ctx, transaction.UserID, transaction.ID)
}

func (s *SQLiteStore) DeleteTransaction(ctx context.Context, userID, transactionID int64) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM transactions WHERE user_id = ? AND id = ?`, userID, transactionID,
	)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted transaction: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) SumTransactions(ctx context.Context, userID int64, from, to time.Time) (int64, int64, error) {
	var income, expense int64
	err := s.db.QueryRowContext(ctx,
		`SELECT
		 COALESCE(SUM(CASE WHEN kind = 'income' THEN amount_paisa ELSE 0 END), 0),
		 COALESCE(SUM(CASE WHEN kind = 'expense' THEN amount_paisa ELSE 0 END), 0)
		 FROM transactions
		 WHERE user_id = ? AND occurred_at_ms >= ? AND occurred_at_ms < ?`,
		userID, from.UTC().UnixMilli(), to.UTC().UnixMilli(),
	).Scan(&income, &expense)
	if err != nil {
		return 0, 0, fmt.Errorf("sum transactions: %w", err)
	}
	return income, expense, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(scanner rowScanner) (model.Transaction, error) {
	var transaction model.Transaction
	var occurredAtMS, createdAtMS, updatedAtMS int64
	err := scanner.Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.Kind,
		&transaction.AmountPaisa,
		&transaction.Currency,
		&transaction.Category,
		&transaction.Note,
		&occurredAtMS,
		&createdAtMS,
		&updatedAtMS,
	)
	if err != nil {
		return model.Transaction{}, err
	}
	transaction.OccurredAt = time.UnixMilli(occurredAtMS).UTC()
	transaction.CreatedAt = time.UnixMilli(createdAtMS).UTC()
	transaction.UpdatedAt = time.UnixMilli(updatedAtMS).UTC()
	return transaction, nil
}
