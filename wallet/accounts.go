package main

type AccountStore struct{
	Accounts map[string]string
}

func NewAccountStore() *AccountStore {
	return &AccountStore{
		Accounts: map[string]string{},
	}
}

func (s *AccountStore) Create(id string, name string) {
	s.Accounts[id] = name 
}

func (s *AccountStore) Exists(id string) bool {
	_, found := s.Accounts[id]
	return found
}