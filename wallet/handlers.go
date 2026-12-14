package main 

import(
	"fmt"
	"net/http"
)

type Handler struct{
	Payments *PaymentService
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request){
	id := r.URL.Query().Get("account")

	if !h.Payments.Accounts.Exists(id) {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}

	balance := h.Payments.Ledger.Balance(id)
	fmt.Fprintf(w, "%s balance: %s\n", id, FormatRupees(balance))
}