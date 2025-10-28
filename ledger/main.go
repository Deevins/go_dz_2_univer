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

// Validatable — интерфейс проверки данных.
type Validatable interface {
	Validate() error
}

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
	Period   string  `json:"period,omitempty"`
}

// Validate проверяет корректность полей транзакции.
func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("transaction amount must be positive")
	}
	if t.Category == "" {
		return errors.New("transaction category cannot be empty")
	}
	return nil
}

// Validate проверяет корректность бюджета.
func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return errors.New("budget limit must be positive")
	}
	if b.Category == "" {
		return errors.New("budget category cannot be empty")
	}
	return nil
}

var (
	transactions []Transaction
	budgets      = make(map[string]Budget)
)

// CheckValid — универсальная функция проверки интерфейса Validatable.
func CheckValid(v Validatable) error {
	return v.Validate()
}

// SetBudget добавляет или обновляет бюджет.
func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}
	budgets[b.Category] = b
	fmt.Printf("Budget set for category '%s': %.2f\n", b.Category, b.Limit)
	return nil
}

// LoadBudgets загружает бюджеты из JSON-файла.
func LoadBudgets(r io.Reader) error {
	var loaded []Budget
	if err := json.NewDecoder(r).Decode(&loaded); err != nil {
		return fmt.Errorf("failed to parse budgets: %w", err)
	}
	for _, b := range loaded {
		if err := SetBudget(b); err != nil {
			fmt.Println("Invalid budget:", err)
		}
	}
	return nil
}

// AddTransaction добавляет новую транзакцию с проверкой валидации и бюджета.
func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	// Проверка бюджета
	if b, ok := budgets[tx.Category]; ok {
		var currentTotal float64
		for _, t := range transactions {
			if t.Category == tx.Category {
				currentTotal += t.Amount
			}
		}
		if currentTotal+tx.Amount > b.Limit {
			return fmt.Errorf("budget exceeded for category '%s': limit %.2f, total would be %.2f",
				tx.Category, b.Limit, currentTotal+tx.Amount)
		}
	}

	tx.ID = len(transactions) + 1
	if tx.Date.IsZero() {
		tx.Date = time.Now()
	}

	transactions = append(transactions, tx)
	fmt.Printf("Added transaction: %+v\n", tx)
	return nil
}

// ListTransactions возвращает все транзакции.
func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}

func handleListTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ListTransactions())
}

func main() {
	fmt.Println("📘 Ledger service started on port 9090")

	// Проверим интерфейс Validatable через универсальную функцию
	fmt.Println("\nTesting validation through interface:")

	txTest := Transaction{Amount: -50, Category: ""}
	bTest := Budget{Category: "", Limit: -100}

	if err := CheckValid(txTest); err != nil {
		fmt.Println("Transaction validation failed:", err)
	} else {
		fmt.Println("Transaction valid")
	}

	if err := CheckValid(bTest); err != nil {
		fmt.Println("Budget validation failed:", err)
	} else {
		fmt.Println("Budget valid")
	}

	//Загрузка бюджетов
	file, err := os.Open("budgets.json")
	if err != nil {
		fmt.Println("⚠️ No budgets.json found, using defaults")
		_ = SetBudget(Budget{Category: "Food", Limit: 5000})
		_ = SetBudget(Budget{Category: "Transport", Limit: 2000})
	} else {
		defer file.Close()
		reader := bufio.NewReader(file)
		if err := LoadBudgets(reader); err != nil {
			fmt.Println("Failed to load budgets:", err)
			return
		}
	}

	fmt.Println("\nTesting transactions with validation and budgets:")

	testTxs := []Transaction{
		{Amount: 1000, Category: "Food", Description: "Groceries"},
		{Amount: 4500, Category: "Food", Description: "Restaurant"}, // превышает лимит
		{Amount: 300, Category: "Transport", Description: "Taxi"},
		{Amount: -500, Category: "Transport", Description: "Negative test"}, // невалидная
	}

	for _, tx := range testTxs {
		if err := AddTransaction(tx); err != nil {
			fmt.Println("error in AddTransaction", err)
		}
	}

	fmt.Println("\n📋 Final list of transactions:")
	for _, tx := range ListTransactions() {
		fmt.Printf(" - [%d] %s: %.2f (%s)\n", tx.ID, tx.Category, tx.Amount, tx.Description)
	}

	r := mux.NewRouter()
	r.HandleFunc("/transactions", handleListTransactions).Methods(http.MethodGet)

	fmt.Println("\n🌐 HTTP endpoint available at: http://localhost:9090/transactions")
	http.ListenAndServe(":9090", r)
}
