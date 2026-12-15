package main

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Ledger struct {
	db *gorm.DB
}

func NewLedger(db *gorm.DB) *Ledger {
	return &Ledger{db: db}
}

func sumBalance(db *gorm.DB, accountID string) (int64, error) {
	var balance int64
	err := db.Model(&LedgerEntry{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("account_id = ?", accountID).
		Scan(&balance).Error
	return balance, err
}

func (l *Ledger) Balance(accountID string) int64 {
	balance, err := sumBalance(l.db, accountID)
	if err != nil {
		return 0
	}
	return balance
}

func (l *Ledger) Transfer(from string, to string, amount int64) error {
	if amount <= 0 {
		return errors.New("Amount cannot be less than or equal to zero")
	}

	return l.db.Transaction(func(tx *gorm.DB) error {
		var sender Account
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", from).
			Take(&sender).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("Sender Account does not exist")
		}
		if err != nil {
			return err
		}

		balance, err := sumBalance(tx, from)
		if err != nil {
			return err
		}
		if from != "BANK" && amount > balance {
			return errors.New("Insufficient Balance")
		}

		note := "transfer"
		entries := []LedgerEntry{
			{AccountID: from, Amount: -amount, Note: &note},
			{AccountID: to, Amount: amount, Note: &note},   
		}
		return tx.Create(&entries).Error
	})
}
