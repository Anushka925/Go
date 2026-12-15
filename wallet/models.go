package main

import "time"

type Account struct {
	ID   string `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name;not null"`
}

func (Account) TableName() string { return "accounts" }

type LedgerEntry struct {
	ID        int64     `gorm:"column:id;primaryKey"`   
	AccountID string    `gorm:"column:account_id;not null"`
	Amount    int64     `gorm:"column:amount;not null"`
	Note      *string   `gorm:"column:note"`           
	CreatedAt time.Time `gorm:"column:created_at"`   
}

func (LedgerEntry) TableName() string { return "ledger_entries" }
