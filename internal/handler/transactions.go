package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/naeimjr/daily-expense-tracker/internal/middleware"
	"github.com/naeimjr/daily-expense-tracker/internal/service"
)

type transactionRequest struct {
	Type        string `json:"type"`
	AmountPaisa int64  `json:"amount_paisa"`
	Category    string `json:"category"`
	Note        string `json:"note"`
	OccurredAt  string `json:"occurred_at"`
}

func (s *Server) createTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	var request transactionRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeBadRequest(w, "Provide one valid JSON object with only supported fields")
		return
	}
	input, err := request.toInput()
	if err != nil {
		writeError(w, err)
		return
	}
	transaction, err := s.transactions.Create(r.Context(), userID, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, transaction)
}

func (s *Server) listTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	query := r.URL.Query()
	limit, err := optionalInteger(query.Get("limit"), 0)
	if err != nil {
		writeError(w, err)
		return
	}
	offset, err := optionalInteger(query.Get("offset"), 0)
	if err != nil {
		writeError(w, err)
		return
	}
	items, limit, offset, err := s.transactions.List(r.Context(), userID, service.ListOptions{
		FromDate: query.Get("from"),
		ToDate:   query.Get("to"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"transactions": items,
		"limit":        limit,
		"offset":       offset,
	})
}

func (s *Server) getTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	transactionID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	transaction, err := s.transactions.Get(r.Context(), userID, transactionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transaction)
}

func (s *Server) updateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	transactionID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	var request transactionRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeBadRequest(w, "Provide one valid JSON object with only supported fields")
		return
	}
	input, err := request.toInput()
	if err != nil {
		writeError(w, err)
		return
	}
	transaction, err := s.transactions.Update(r.Context(), userID, transactionID, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transaction)
}

func (s *Server) deleteTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	transactionID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if err := s.transactions.Delete(r.Context(), userID, transactionID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, service.ErrInvalidCredentials)
		return
	}
	query := r.URL.Query()
	summary, err := s.transactions.Summary(r.Context(), userID, query.Get("period"), query.Get("date"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) categories(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string][]string{
		"suggested_categories": []string{
			"Food", "Transport", "Housing", "Utilities", "Health", "Shopping",
			"Education", "Entertainment", "Salary", "Business", "Other",
		},
	})
}

func (request transactionRequest) toInput() (service.TransactionInput, error) {
	var occurredAt time.Time
	if strings.TrimSpace(request.OccurredAt) != "" {
		parsed, err := time.Parse(time.RFC3339, request.OccurredAt)
		if err != nil {
			return service.TransactionInput{}, fmt.Errorf("%w: occurred_at must be RFC3339, for example 2026-11-13T09:30:00+06:00", service.ErrInvalidInput)
		}
		occurredAt = parsed
	}
	return service.TransactionInput{
		Kind:        request.Type,
		AmountPaisa: request.AmountPaisa,
		Category:    request.Category,
		Note:        request.Note,
		OccurredAt:  occurredAt,
	}, nil
}

func optionalInteger(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%w: expected an integer query parameter", service.ErrInvalidInput)
	}
	return value, nil
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: transaction ID must be a positive integer", service.ErrInvalidInput)
	}
	return id, nil
}
