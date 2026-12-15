package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	Payments *PaymentService
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("account")

	if !h.Payments.Accounts.Exists(id) {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}

	balance := h.Payments.Ledger.Balance(id)
	fmt.Fprintf(w, "%s balance: %s\n", id, FormatRupees(balance))
}

type SendRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

func (h *Handler) Send(w http.ResponseWriter, r *http.Request) {
	var req SendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.Payments.Send(req.From, req.To, req.Amount); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Sent %s from %s to %s\n", FormatRupees(req.Amount), req.From, req.To)
}

type CreateAccountRequest struct{
	ID string
	Name string
}
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request){
	var req CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := h.Payments.Accounts.Create(req.ID, req.Name); err != nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Created Account with Id %s Name %s" , req.ID , req.Name)

}