package ledger

import (
	"errors"
)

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

// CheckValid — универсальная функция проверки интерфейса Validatable.
func CheckValid(v Validatable) error {
	return v.Validate()
}
