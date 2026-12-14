package main

import "fmt"

func main() {
	rahul := &Account{Id: "1", Owner: "Rahul"}
	priya := &Account{Id: "2", Owner: "Priya"}

	rahul.Deposit(10000)

	if err := Transfer(rahul,priya,5000); err != nil{
		fmt.Println("Error", err)
	}
	fmt.Println("Current balance in Rahul account",FormatRupees(rahul.Balance))
	fmt.Println("Current Balance in Priya account", FormatRupees(priya.Balance))

	if err := GiveBonus(rahul, 5000);err != nil{
		fmt.Println("Error",err)
	}

	ledger := &Ledger{}

	ledger.Transfer("BANK", "rahul", 10000)   
	ledger.Transfer("BANK", "priya", 5000)    
	ledger.Transfer("rahul", "SHOP", 3000)

	fmt.Println("Number of lines:", len(ledger.Entries))
	fmt.Println(ledger.Entries)

	fmt.Println("Rahul balance:", FormatRupees(ledger.Balance("rahul")))
	fmt.Println("Priya balance:", FormatRupees(ledger.Balance("priya")))


	// Transfer
	if err := ledger.Transfer("rahul", "priya", 2000); err != nil {
		fmt.Println("Errors", err)
	}
	if  err := ledger.Transfer("rahul","priya", 9999); err != nil{
		fmt.Println("Errors", err)
	}

	fmt.Println("Rahul Balance",FormatRupees(ledger.Balance("rahul")))
	fmt.Println("Rahul Balance",FormatRupees(ledger.Balance("priya")))
    fmt.Println("Number of lines:", len(ledger.Entries))

	fmt.Println("Total of all lines", ledger.Total())
}
