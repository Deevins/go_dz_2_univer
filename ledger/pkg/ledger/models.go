package ledger

import "time"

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
