package api

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

// Server — HTTP сервер.
type Server struct {
	addr string
}

// NewServer создаёт новый сервер.
func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

// Start запускает HTTP сервер (блокирующий вызов).
func (s *Server) Start() error {
	r := mux.NewRouter()

	// префикс /api
	apiRouter := r.PathPrefix("/api").Subrouter()

	// маршруты
	apiRouter.HandleFunc("/transactions", CreateTransactionHandler).Methods(http.MethodPost)
	apiRouter.HandleFunc("/transactions", ListTransactionsHandler).Methods(http.MethodGet)

	apiRouter.HandleFunc("/budgets", CreateBudgetHandler).Methods(http.MethodPost)
	apiRouter.HandleFunc("/budgets", ListBudgetsHandler).Methods(http.MethodGet)

	// middleware — применим ко всем api-роутам
	apiRouter.Use(func(next http.Handler) http.Handler {
		return LoggerMiddleware(next)
	})

	// чтобы middleware сработал и для корневых router'ов (если нужно), можно подключить к r тоже:
	r.Use(func(next http.Handler) http.Handler {
		return LoggerMiddleware(next)
	})

	fmt.Printf("Gateway server started at %s\n", s.addr)
	return http.ListenAndServe(s.addr, r)
}
