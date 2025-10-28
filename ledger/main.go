package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
)

// Transaction — модель финансовой транзакции.
type Transaction struct {
	ID          int       `json:"id"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}

// Budget — модель бюджета для категории.
type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Period   string  `json:"period,omitempty"` // можно не использовать
}

var (
	transactions []Transaction             // хранилище транзакций
	budgets      = make(map[string]Budget) // хранилище бюджетов
)

// SetBudget добавляет или обновляет бюджет.
func SetBudget(b Budget) {
	budgets[b.Category] = b
	fmt.Printf("✅ Budget set for category '%s': %.2f\n", b.Category, b.Limit)
}

// LoadBudgets загружает бюджеты из JSON-файла.
func LoadBudgets(r io.Reader) error {
	var loaded []Budget
	if err := json.NewDecoder(r).Decode(&loaded); err != nil {
		return fmt.Errorf("failed to parse budgets: %w", err)
	}
	for _, b := range loaded {
		SetBudget(b)
	}
	return nil
}

// AddTransaction добавляет новую транзакцию с проверкой бюджета.
func AddTransaction(tx Transaction) error {
	if tx.Amount == 0 {
		return errors.New("transaction amount cannot be zero")
	}

	// Проверка бюджета, если есть
	if b, ok := budgets[tx.Category]; ok {
		var currentTotal float64
		for _, t := range transactions {
			if t.Category == tx.Category {
				currentTotal += t.Amount
			}
		}
		if currentTotal+tx.Amount > b.Limit {
			return fmt.Errorf("budget exceeded for category '%s': limit %.2f, tried to add %.2f (total would be %.2f)",
				tx.Category, b.Limit, tx.Amount, currentTotal+tx.Amount)
		}
	}

	// Присвоение ID и даты
	tx.ID = len(transactions) + 1
	if tx.Date.IsZero() {
		tx.Date = time.Now()
	}

	transactions = append(transactions, tx)
	fmt.Printf("✅ Added transaction: %+v\n", tx)
	return nil
}

// ListTransactions возвращает все транзакции.
func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}

// HTTP-обработчик для /transactions
func handleListTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ListTransactions())
}

func main() {
	fmt.Println("📘 Ledger service started on port 9090")

	// 1️⃣ Загрузка бюджетов из файла
	file, err := os.Open("budgets.json")
	if err != nil {
		fmt.Println("⚠️ No budgets.json found, using default budgets")
		// если файла нет — создаем дефолтные бюджеты
		SetBudget(Budget{Category: "Food", Limit: 5000})
		SetBudget(Budget{Category: "Transport", Limit: 2000})
	} else {
		defer file.Close()
		reader := bufio.NewReader(file)
		if err := LoadBudgets(reader); err != nil {
			fmt.Println("❌ Failed to load budgets:", err)
			return
		}
	}

	// 2️⃣ Пробные транзакции
	fmt.Println("\n💰 Testing transactions:")

	err = AddTransaction(Transaction{Amount: 1200, Category: "Food", Description: "Groceries"})
	if err != nil {
		fmt.Println("❌", err)
	}

	err = AddTransaction(Transaction{Amount: 4500, Category: "Food", Description: "Restaurant"})
	if err != nil {
		fmt.Println("❌", err)
	}

	err = AddTransaction(Transaction{Amount: 300, Category: "Transport", Description: "Taxi"})
	if err != nil {
		fmt.Println("❌", err)
	}

	err = AddTransaction(Transaction{Amount: 2500, Category: "Transport", Description: "Fuel"})
	if err != nil {
		fmt.Println("❌", err)
	}

	fmt.Println("\n📋 Final list of transactions:")
	for _, tx := range ListTransactions() {
		fmt.Printf(" - [%d] %s: %.2f (%s)\n", tx.ID, tx.Category, tx.Amount, tx.Description)
	}

	// 3️⃣ HTTP API
	r := mux.NewRouter()
	r.HandleFunc("/transactions", handleListTransactions).Methods(http.MethodGet)

	fmt.Println("\n🌐 HTTP endpoint available at: http://localhost:9090/transactions")
	http.ListenAndServe(":9090", r)
}
