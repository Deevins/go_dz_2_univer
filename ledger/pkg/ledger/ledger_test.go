package ledger

import (
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{
			name: "valid",
			tx: Transaction{
				Amount:   100,
				Category: "Food",
			},
			wantErr: false,
		},
		{
			name: "zero amount",
			tx: Transaction{
				Amount:   0,
				Category: "Food",
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			tx: Transaction{
				Amount:   -10,
				Category: "Food",
			},
			wantErr: true,
		},
		{
			name: "empty category",
			tx: Transaction{
				Amount:   100,
				Category: "",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.tx.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("did not expect error, got: %v", err)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		b       Budget
		wantErr bool
	}{
		{
			name: "valid",
			b: Budget{
				Category: "Food",
				Limit:    5000,
			},
			wantErr: false,
		},
		{
			name: "zero limit",
			b: Budget{
				Category: "Food",
				Limit:    0,
			},
			wantErr: true,
		},
		{
			name: "negative limit",
			b: Budget{
				Category: "Food",
				Limit:    -1,
			},
			wantErr: true,
		},
		{
			name: "empty category",
			b: Budget{
				Category: "",
				Limit:    5000,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.b.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("did not expect error, got: %v", err)
			}
		})
	}
}

func TestAddTransactionWithBudgetLimit(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	// устанавливаем бюджет
	if err := SetBudget(Budget{Category: "Food", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget returned error: %v", err)
	}

	// транзакция в пределах лимита
	if err := AddTransaction(Transaction{Amount: 1000, Category: "Food"}); err != nil {
		t.Fatalf("AddTransaction returned unexpected error: %v", err)
	}

	txList := ListTransactions()
	if len(txList) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(txList))
	}

	// транзакция, превышающая лимит по сумме
	err := AddTransaction(Transaction{Amount: 4500, Category: "Food"})
	if err == nil {
		t.Fatalf("expected budget exceeded error, got nil")
	}

	if err.Error() != "budget exceeded" {
		t.Fatalf("expected error 'budget exceeded', got: %v", err)
	}

	// количество транзакций не должно увеличиться
	txList = ListTransactions()
	if len(txList) != 1 {
		t.Fatalf("expected 1 transaction after exceeded attempt, got %d", len(txList))
	}
}

func TestReset(t *testing.T) {
	Reset()
	defer Reset()

	if err := SetBudget(Budget{Category: "Food", Limit: 1000}); err != nil {
		t.Fatalf("SetBudget error: %v", err)
	}
	if err := AddTransaction(Transaction{Amount: 100, Category: "Food"}); err != nil {
		t.Fatalf("AddTransaction error: %v", err)
	}

	if len(ListTransactions()) == 0 {
		t.Fatalf("expected non-empty transactions before Reset")
	}
	if len(ListBudgets()) == 0 {
		t.Fatalf("expected non-empty budgets before Reset")
	}

	Reset()

	if len(ListTransactions()) != 0 {
		t.Fatalf("expected no transactions after Reset, got %d", len(ListTransactions()))
	}
	if len(ListBudgets()) != 0 {
		t.Fatalf("expected no budgets after Reset, got %d", len(ListBudgets()))
	}
}
