package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

var (
	transactions []Transaction
	budgets      = make(map[string]Budget)
)

// SetBudget добавляет или обновляет бюджет.
func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}
	budgets[b.Category] = b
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
			return errors.New("budget exceeded")
		}
	}

	tx.ID = len(transactions) + 1
	if tx.Date.IsZero() {
		tx.Date = time.Now()
	}

	transactions = append(transactions, tx)
	return nil
}

// ListTransactions возвращает все транзакции.
func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}

// ListBudgets возвращает все бюджеты.
func ListBudgets() []Budget {
	var list []Budget
	for _, b := range budgets {
		list = append(list, b)
	}
	return list
}

// Reset очищает хранилище транзакций и бюджетов (используется в тестах).
func Reset() {
	transactions = nil
	budgets = make(map[string]Budget)
}
