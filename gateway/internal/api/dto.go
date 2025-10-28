package api

import (
	"time"

	"github.com/Deevins/go_dz_2_univer/ledger/pkg/ledger"
)

// CreateTransactionRequest — DTO запроса создания транзакции.
type CreateTransactionRequest struct {
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	// Ожидаем формат даты "YYYY-MM-DD". Можно оставить пустым — тогда ledger установит time.Now().
	Date string `json:"date,omitempty"`
}

// TransactionResponse — DTO ответа транзакции.
type TransactionResponse struct {
	ID          int     `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	// Вернём как YYYY-MM-DD
	Date string `json:"date"`
}

// CreateBudgetRequest — DTO запроса создания/обновления бюджета.
type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

// BudgetResponse — DTO ответа бюджета.
type BudgetResponse struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

// ---------- конвертеры DTO <-> domain ----------

// ToDomainTransaction конвертирует DTO в ledger.Transaction.
// Парсит дату в формате "2006-01-02". Если пустая — оставляет zero time.
func ToDomainTransaction(req CreateTransactionRequest) (ledger.Transaction, error) {
	tx := ledger.Transaction{
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
	}
	if req.Date != "" {
		// ожидаем YYYY-MM-DD (без временной зоны)
		if t, err := time.Parse("2006-01-02", req.Date); err == nil {
			tx.Date = t
		} else {
			// Также пробуем более строгий RFC3339
			if t2, err2 := time.Parse(time.RFC3339, req.Date); err2 == nil {
				tx.Date = t2
			} else {
				return ledger.Transaction{}, err2
			}
		}
	}
	return tx, nil
}

// ToTransactionResponse конвертирует ledger.Transaction в DTO.
func ToTransactionResponse(tx ledger.Transaction) TransactionResponse {
	dateStr := tx.Date.Format("2006-01-02")
	return TransactionResponse{
		ID:          tx.ID,
		Amount:      tx.Amount,
		Category:    tx.Category,
		Description: tx.Description,
		Date:        dateStr,
	}
}

// ToDomainBudget конвертирует DTO в ledger.Budget.
func ToDomainBudget(req CreateBudgetRequest) ledger.Budget {
	return ledger.Budget{
		Category: req.Category,
		Limit:    req.Limit,
	}
}

// ToBudgetResponse конвертирует ledger.Budget в DTO.
func ToBudgetResponse(b ledger.Budget) BudgetResponse {
	return BudgetResponse{
		Category: b.Category,
		Limit:    b.Limit,
	}
}
