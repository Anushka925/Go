package main

import (
	"fmt"
	"net/http"
)

func main() {
	accounts := NewAccountStore()
	accounts.Create("BANK", "Outside money")
	accounts.Create("SHOP", "Shops")
	accounts.Create("raj", "Raj Patel")
	accounts.Create("anu", "Anu Yadav")

	ledger := &Ledger{}
	payments := NewPaymentService(accounts, ledger)

	payments.Send("BANK", "raj", 10000) // give Raj ₹100 to start

	h := &Handler{Payments: payments}
	http.HandleFunc("GET /balance", h.GetBalance)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
