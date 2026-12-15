package main

import (
	"errors"

	"gorm.io/gorm"
)

var ErrAccountExists = errors.New("account already exists")

type AccountStore struct {
	db *gorm.DB
}

func NewAccountStore(db *gorm.DB) *AccountStore {
	return &AccountStore{db: db}
}

func (s *AccountStore) Create(id string, name string) error {
	err := s.db.Create(&Account{ID: id, Name: name}).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrAccountExists
		}
		return err
	}
	return nil
}

func (s *AccountStore) Exists(id string) bool {
	var count int64
	err := s.db.Model(&Account{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false
	}
	return count > 0
}
