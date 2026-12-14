package main

import (
	"fmt"
	"sync"
)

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
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			payments.Send("raj", "anu", 10)
		}()
	}
	wg.Wait()

	fmt.Println("Raj:", FormatRupees(ledger.Balance("raj")))
	fmt.Println("Anu:", FormatRupees(ledger.Balance("anu")))
	fmt.Println("Number of lines:", len(ledger.Entries))
	fmt.Println("Total of all lines:", ledger.Total())
}