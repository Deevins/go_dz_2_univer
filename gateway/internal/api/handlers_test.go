package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Deevins/go_dz_2_univer/ledger/pkg/ledger"
	"github.com/gorilla/mux"
)

func setupRouter() http.Handler {
	r := mux.NewRouter()

	apiRouter := r.PathPrefix("/api").Subrouter()
	apiRouter.HandleFunc("/transactions", CreateTransactionHandler).Methods(http.MethodPost)
	apiRouter.HandleFunc("/transactions", ListTransactionsHandler).Methods(http.MethodGet)
	apiRouter.HandleFunc("/budgets", CreateBudgetHandler).Methods(http.MethodPost)
	apiRouter.HandleFunc("/budgets", ListBudgetsHandler).Methods(http.MethodGet)

	apiRouter.Use(LoggerMiddleware)
	r.Use(LoggerMiddleware)

	return r
}

func TestBudgetHandlers(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		// POST /api/budgets
		body := []byte(`{"category":"Food","limit":5000}`)
		req := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusCreated, w.Code, w.Body.String())
		}

		if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("expected Content-Type application/json; charset=utf-8, got %s", ct)
		}

		var resp BudgetResponse
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if resp.Category != "Food" || resp.Limit != 5000 {
			t.Fatalf("unexpected response: %+v", resp)
		}

		// GET /api/budgets
		req2 := httptest.NewRequest(http.MethodGet, "/api/budgets", nil)
		w2 := httptest.NewRecorder()

		router.ServeHTTP(w2, req2)

		if w2.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusOK, w2.Code, w2.Body.String())
		}

		var list []BudgetResponse
		if err := json.Unmarshal(w2.Body.Bytes(), &list); err != nil {
			t.Fatalf("failed to unmarshal budgets list: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 budget, got %d", len(list))
		}
	})

	t.Run("invalid_limit", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		body := []byte(`{"category":"Food","limit":0}`)
		req := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
		}

		if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("expected Content-Type application/json; charset=utf-8, got %s", ct)
		}

		var errResp errorResp
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if errResp.Error == "" {
			t.Fatalf("expected error message, got empty")
		}
	})

	t.Run("invalid_json", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		body := []byte(`{"category":"Food","limit":}`)
		req := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
		}

		if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("expected Content-Type application/json; charset=utf-8, got %s", ct)
		}

		var errResp errorResp
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if errResp.Error == "" {
			t.Fatalf("expected error message, got empty")
		}
	})
}

func TestTransactionHandlers(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		// Сначала создаём бюджет
		bBody := []byte(`{"category":"Food","limit":5000}`)
		bReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader(bBody))
		bReq.Header.Set("Content-Type", "application/json")
		bW := httptest.NewRecorder()
		router.ServeHTTP(bW, bReq)
		if bW.Code != http.StatusCreated {
			t.Fatalf("expected status %d for budget, got %d, body: %s", http.StatusCreated, bW.Code, bW.Body.String())
		}

		// POST /api/transactions
		tBody := []byte(`{"amount":1000,"category":"Food","description":"Lunch","date":"2025-09-10"}`)
		tReq := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(tBody))
		tReq.Header.Set("Content-Type", "application/json")
		tW := httptest.NewRecorder()

		router.ServeHTTP(tW, tReq)

		if tW.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusCreated, tW.Code, tW.Body.String())
		}

		if ct := tW.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("expected Content-Type application/json; charset=utf-8, got %s", ct)
		}

		var resp TransactionResponse
		if err := json.Unmarshal(tW.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to unmarshal transaction response: %v", err)
		}
		if resp.Amount != 1000 || resp.Category != "Food" || resp.Description != "Lunch" {
			t.Fatalf("unexpected transaction response: %+v", resp)
		}

		// GET /api/transactions
		gReq := httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
		gW := httptest.NewRecorder()

		router.ServeHTTP(gW, gReq)

		if gW.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusOK, gW.Code, gW.Body.String())
		}

		var list []TransactionResponse
		if err := json.Unmarshal(gW.Body.Bytes(), &list); err != nil {
			t.Fatalf("failed to unmarshal transactions list: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 transaction, got %d", len(list))
		}
	})

	t.Run("exceeded_budget", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		// Бюджет 1000
		bBody := []byte(`{"category":"Food","limit":1000}`)
		bReq := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewReader(bBody))
		bReq.Header.Set("Content-Type", "application/json")
		bW := httptest.NewRecorder()
		router.ServeHTTP(bW, bReq)
		if bW.Code != http.StatusCreated {
			t.Fatalf("expected status %d for budget, got %d, body: %s", http.StatusCreated, bW.Code, bW.Body.String())
		}

		// первая транзакция 800 — ок
		tBody1 := []byte(`{"amount":800,"category":"Food","description":"Groceries","date":"2025-09-10"}`)
		tReq1 := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(tBody1))
		tReq1.Header.Set("Content-Type", "application/json")
		tW1 := httptest.NewRecorder()
		router.ServeHTTP(tW1, tReq1)
		if tW1.Code != http.StatusCreated {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusCreated, tW1.Code, tW1.Body.String())
		}

		// вторая транзакция 300 — превышает суммарно лимит
		tBody2 := []byte(`{"amount":300,"category":"Food","description":"Restaurant","date":"2025-09-11"}`)
		tReq2 := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(tBody2))
		tReq2.Header.Set("Content-Type", "application/json")
		tW2 := httptest.NewRecorder()
		router.ServeHTTP(tW2, tReq2)

		if tW2.Code != http.StatusConflict {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusConflict, tW2.Code, tW2.Body.String())
		}

		var errResp errorResp
		if err := json.Unmarshal(tW2.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if errResp.Error != "budget exceeded" {
			t.Fatalf("expected error 'budget exceeded', got '%s'", errResp.Error)
		}
	})

	t.Run("bad_json", func(t *testing.T) {
		ledger.Reset()
		router := setupRouter()

		body := []byte(`{"amount":100,"category":"Food","description":"Bad JSON",`)
		req := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d, body: %s", http.StatusBadRequest, w.Code, w.Body.String())
		}

		if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("expected Content-Type application/json; charset=utf-8, got %s", ct)
		}

		var errResp errorResp
		if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if errResp.Error == "" {
			t.Fatalf("expected non-empty error message")
		}
	})
}
