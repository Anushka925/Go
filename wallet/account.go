package main

import "errors"

type Account struct {
	Id      string
	Owner   string
	Balance int64
}

func (a *Account) Deposit(amount int64) error {
	if amount <= 0 {
		return errors.New("Amount must be greater then zero")
	}
	a.Balance += amount
	return nil
}

func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return errors.New("Amount must be greater then zero")
	}
	if amount > a.Balance {
		return errors.New("Insufficient Balance")
	}
	a.Balance -= amount
	return nil

}



func Transfer(from *Account, to *Account, amount int64) error {

	if err := from.Withdraw(amount); err != nil {
		return err
	}

	if err := to.Deposit(amount); err != nil {
		return err
	}

	return nil
}

func GiveBonus(acc *Account, bonus int64) error{
	if err := acc.Deposit(bonus);err != nil{
		return err
	}
	return nil
}
