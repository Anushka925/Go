package main

import (
	"errors"
	"sync"
)

type Entry struct{
	AccountID string
	Amount int64
	Note string
}

type Ledger struct{
	mu sync.Mutex
	Entries []Entry
	Accounts map[string]string
}
func (l *Ledger) Balance(accountID string) int64 {
	var total int64 = 0

	for _, e := range l.Entries {
		if e.AccountID == accountID {
			total = total + e.Amount
		}
	}

	return total
}

func (l *Ledger) Transfer(from string, to string, amount int64) error{
	l.mu.Lock()
	defer l.mu.Unlock()
	if amount <= 0 {
		return errors.New("Amount cannot be less then or equal to Zero")
	}

	if from != "BANK" && amount > l.Balance(from) {
		return errors.New("Insufficient Balance")
	}

	l.Entries = append(l.Entries, Entry{AccountID: from, Amount: -amount, Note: "transfer"})
	l.Entries = append(l.Entries, Entry{AccountID: to, Amount: amount, Note: "transfer"})

	return nil

}

func (l*Ledger) Total() int64 {
	var total int64 = 0

	for _ , e := range l.Entries{
		total = total + e.Amount
	}
	return total

}