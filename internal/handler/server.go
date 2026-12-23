package handler

import (
	"net/http"

	"github.com/naeimjr/daily-expense-tracker/internal/middleware"
	"github.com/naeimjr/daily-expense-tracker/internal/service"
)

type Server struct {
	auth         *service.Auth
	transactions *service.Transactions
}

func New(auth *service.Auth, transactions *service.Transactions) http.Handler {
	server := &Server{auth: auth, transactions: transactions}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", server.health)
	mux.HandleFunc("POST /api/v1/auth/register", server.register)
	mux.HandleFunc("POST /api/v1/auth/login", server.login)
	mux.Handle("GET /api/v1/categories", middleware.RequireAuth(auth, http.HandlerFunc(server.categories)))
	mux.Handle("GET /api/v1/transactions", middleware.RequireAuth(auth, http.HandlerFunc(server.listTransactions)))
	mux.Handle("POST /api/v1/transactions", middleware.RequireAuth(auth, http.HandlerFunc(server.createTransaction)))
	mux.Handle("GET /api/v1/transactions/{id}", middleware.RequireAuth(auth, http.HandlerFunc(server.getTransaction)))
	mux.Handle("PUT /api/v1/transactions/{id}", middleware.RequireAuth(auth, http.HandlerFunc(server.updateTransaction)))
	mux.Handle("DELETE /api/v1/transactions/{id}", middleware.RequireAuth(auth, http.HandlerFunc(server.deleteTransaction)))
	mux.Handle("GET /api/v1/summary", middleware.RequireAuth(auth, http.HandlerFunc(server.summary)))
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
