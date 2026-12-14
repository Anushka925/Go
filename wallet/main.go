package main

import "fmt"

func main() {
	accounts := NewAccountStore()
	accounts.Create("BANK", "Outside money")
	accounts.Create("SHOP", "Shops")
	accounts.Create("raj", "Raj Patel")
	accounts.Create("anu", "Anu Yadav")

	ledger := &Ledger{}
	payments := NewPaymentService(accounts, ledger)

	payments.Send("BANK", "raj", 10000)

	if err := payments.Send("raj", "anu", 2000); err != nil {
		fmt.Println("Error:", err)
	}

	if err := payments.Send("raj", "anuu", 1000); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("Raj:", FormatRupees(ledger.Balance("raj")))
	fmt.Println("Anu:", FormatRupees(ledger.Balance("anu")))
	fmt.Println("Total of all lines:", ledger.Total())
}