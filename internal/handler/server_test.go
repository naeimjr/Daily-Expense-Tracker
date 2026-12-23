package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/naeimjr/daily-expense-tracker/internal/handler"
	"github.com/naeimjr/daily-expense-tracker/internal/model"
	"github.com/naeimjr/daily-expense-tracker/internal/repository"
	"github.com/naeimjr/daily-expense-tracker/internal/service"
)

func TestHTTPRegisterCreateSummaryAndIsolation(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	secret := strings.Repeat("test-secret-", 4)
	auth, err := service.NewAuth(store, secret)
	if err != nil {
		t.Fatalf("create auth: %v", err)
	}
	transactions, err := service.NewTransactions(store, time.FixedZone("BDT", 6*60*60))
	if err != nil {
		t.Fatalf("create transactions: %v", err)
	}
	server := httptest.NewServer(handler.New(auth, transactions))
	defer server.Close()

	var session struct {
		User  model.User `json:"user"`
		Token string     `json:"token"`
	}
	registerStatus := requestJSON(t, server.Client(), http.MethodPost, server.URL+"/api/v1/auth/register", "", map[string]string{
		"name": "Amina", "email": "amina@example.com", "password": "correct-horse",
	}, &session)
	if registerStatus != http.StatusCreated || session.Token == "" {
		t.Fatalf("register status=%d token-empty=%t", registerStatus, session.Token == "")
	}

	var created model.Transaction
	createStatus := requestJSON(t, server.Client(), http.MethodPost, server.URL+"/api/v1/transactions", session.Token, map[string]any{
		"type": "expense", "amount_paisa": 12550, "category": "Food",
		"occurred_at": "2026-11-13T09:30:00+06:00",
	}, &created)
	if createStatus != http.StatusCreated || created.AmountPaisa != 12550 {
		t.Fatalf("create status=%d transaction=%#v", createStatus, created)
	}

	var summary model.Summary
	summaryStatus := requestJSON(t, server.Client(), http.MethodGet, server.URL+"/api/v1/summary?period=daily&date=2026-11-13", session.Token, nil, &summary)
	if summaryStatus != http.StatusOK || summary.TotalExpensePaisa != 12550 {
		t.Fatalf("summary status=%d summary=%#v", summaryStatus, summary)
	}

	secondSession := struct {
		User  model.User `json:"user"`
		Token string     `json:"token"`
	}{}
	status := requestJSON(t, server.Client(), http.MethodPost, server.URL+"/api/v1/auth/register", "", map[string]string{
		"name": "Bilal", "email": "bilal@example.com", "password": "correct-horse",
	}, &secondSession)
	if status != http.StatusCreated {
		t.Fatalf("register second user status=%d", status)
	}
	otherUserStatus := requestJSON(t, server.Client(), http.MethodGet, server.URL+"/api/v1/transactions/"+jsonNumber(created.ID), secondSession.Token, nil, nil)
	if otherUserStatus != http.StatusNotFound {
		t.Fatalf("other-user read status=%d, want 404", otherUserStatus)
	}

	unauthorized := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
	unauthorizedResponse := httptest.NewRecorder()
	handler.New(auth, transactions).ServeHTTP(unauthorizedResponse, unauthorized)
	if unauthorizedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list status=%d, want 401", unauthorizedResponse.Code)
	}
}

func TestHTTPRejectsMalformedAndUnknownJSONFields(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	auth, err := service.NewAuth(store, strings.Repeat("s", 32))
	if err != nil {
		t.Fatalf("create auth: %v", err)
	}
	transactions, err := service.NewTransactions(store, time.UTC)
	if err != nil {
		t.Fatalf("create transactions: %v", err)
	}
	server := httptest.NewServer(handler.New(auth, transactions))
	defer server.Close()

	for _, body := range []string{
		`{"name":"Amina","email":"amina@example.com","password":"correct-horse","surprise":true}`,
		`{"name":`,
	} {
		request, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/auth/register", bytes.NewBufferString(body))
		if err != nil {
			t.Fatalf("create request: %v", err)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := server.Client().Do(request)
		if err != nil {
			t.Fatalf("send request: %v", err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("body %q status=%d, want 400", body, response.StatusCode)
		}
	}
}

func requestJSON(t *testing.T, client *http.Client, method, url, token string, body any, output any) int {
	t.Helper()
	var encoded []byte
	var err error
	if body != nil {
		encoded, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
	}
	request, err := http.NewRequest(method, url, bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer response.Body.Close()
	if output != nil {
		if err := json.NewDecoder(response.Body).Decode(output); err != nil {
			t.Fatalf("decode response (status %d): %v", response.StatusCode, err)
		}
	}
	return response.StatusCode
}

func jsonNumber(value int64) string {
	return strconv.FormatInt(value, 10)
}
