package main 

import "errors"


type LedgerStore interface {
	Balance(accountID string) int64
	Transfer(from string, to string, amount int64) error
}
type PaymentService struct{
	Accounts *AccountStore
	Ledger LedgerStore
}

func NewPaymentService(accounts *AccountStore, ledger LedgerStore) *PaymentService {
	return &PaymentService{Accounts: accounts, Ledger: ledger}
}

func (p *PaymentService) Send( from string , to string , amount int64) error{
	if !p.Accounts.Exists(from){
		return errors.New("Sender Account does not exist")
	}
	if !p.Accounts.Exists(to){
		return errors.New("Receiver account does not exist")
	}
	return p.Ledger.Transfer(from,to,amount)
}