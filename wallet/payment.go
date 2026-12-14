package main 

import "errors"

type PaymentService struct{
	Accounts *AccountStore
	Ledger *Ledger
}

func NewPaymentService(accounts *AccountStore,ledger *Ledger) *PaymentService{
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