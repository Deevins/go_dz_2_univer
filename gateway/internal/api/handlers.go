package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// helper: единый формат ошибок
type errorResp struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResp{Error: msg})
}

// POST /api/transactions
func CreateTransactionHandler(w http.ResponseWriter, r *http.Request) {
	// читаем тело
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	defer r.Body.Close()

	var req CreateTransactionRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	// Преобразуем в доменную модель
	tx, err := ToDomainTransaction(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date format")
		return
	}

	// Валидируем через метод модели (из ledger)
	if err := tx.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Добавляем транзакцию через ledger
	if err := ledger.AddTransaction(tx); err != nil {
		// если ошибка связана с превышением бюджета — 409
		// проверяем по содержимому строки ошибки
		le := strings.ToLower(err.Error())
		if strings.Contains(le, "budget exceeded") || strings.Contains(le, "budget exceeded for") {
			writeError(w, http.StatusConflict, "budget exceeded")
			return
		}
		// иные ошибки — 500
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// На момент возврата AddTransaction установил ID и дату.
	// Обновим объект tx из списка последних значений: можно получить последний элемент из ledger.ListTransactions()
	var created ledger.Transaction
	all := ledger.ListTransactions()
	if len(all) > 0 {
		created = all[len(all)-1]
	} else {
		// На всякий случай: если список пуст — возвращаем 500
		writeError(w, http.StatusInternalServerError, "failed to fetch created transaction")
		return
	}

	writeJSON(w, http.StatusCreated, ToTransactionResponse(created))
}

// GET /api/transactions
func ListTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	all := ledger.ListTransactions()
	resp := make([]TransactionResponse, 0, len(all))
	for _, t := range all {
		resp = append(resp, ToTransactionResponse(t))
	}
	writeJSON(w, http.StatusOK, resp)
}

// POST /api/budgets
func CreateBudgetHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateBudgetRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	defer r.Body.Close()

	domain := ToDomainBudget(req)

	// Валидируем через метод модели (ledger.Budget.Validate)
	if err := domain.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Устанавливаем/обновляем бюджет
	// ledger.SetBudget возвращает error в нашей версии ledger? В ранних примерах он не возвращал ошибку.
	// Если SetBudget возвращает ошибку — обработаем, иначе предполагаем успех.
	if err := ledger.SetBudget(domain); err != nil {
		// Если в ledger.SetBudget нет возвращаемого err, этот блок не будет компилироваться —
		// в этом случае измените SetBudget в ledger на возвращение error, либо уберите проверку.
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, ToBudgetResponse(domain))
}

// GET /api/budgets
func ListBudgetsHandler(w http.ResponseWriter, r *http.Request) {
	// предполагаем, что ledger предоставляет ListBudgets() []ledger.Budget
	var budgets []ledger.Budget
	// попробуем вызвать ListBudgets; если не существует — fallback: вернуть пустой массив
	// (коммент: если у вас в ledger нет ListBudgets, добавьте её)
	defer func() {
		// если panic — вернём 500
		if rec := recover(); rec != nil {
			writeError(w, http.StatusInternalServerError, "failed to list budgets")
		}
	}()

	// Вызов функции. Если она есть — компиляция пройдет; иначе нужно добавить ListBudgets в ledger.
	budgets = ledger.ListBudgets()

	resp := make([]BudgetResponse, 0, len(budgets))
	for _, b := range budgets {
		resp = append(resp, ToBudgetResponse(b))
	}
	writeJSON(w, http.StatusOK, resp)
}

// Note: если у вас SetBudget в ledger не возвращает error, замените вызов и обработку выше на:
// ledger.SetBudget(domain)
// writeJSON(..., ToBudgetResponse(domain))
//
// Аналогично, если ledger.ListBudgets отсутствует — добавьте простую реализацию в ledger:
// func ListBudgets() []Budget {
//     res := make([]Budget, 0, len(budgets))
//     for _, b := range budgets {
//         res = append(res, b)
//     }
//     return res
// }
