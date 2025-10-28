package main

import (
	"fmt"
	"github.com/Deevins/go_dz_2_univer/ledger/pkg/ledger"
)

func main() {
	fmt.Println("Ledger service started")

	_ = ledger.SetBudget(ledger.Budget{Category: "Food", Limit: 5000})
	_ = ledger.AddTransaction(ledger.Transaction{Amount: 200, Category: "Food", Description: "Lunch"})

	fmt.Println("Transactions:", ledger.ListTransactions())
}
