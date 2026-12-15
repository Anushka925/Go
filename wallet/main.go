package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal("cannot open database: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("cannot get database handle: ", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("cannot reach database: ", err)
	}
	fmt.Println("Connected to database")

	accounts := NewAccountStore(db)
	ledger := NewLedger(db)
	payments := NewPaymentService(accounts, ledger)

	h := &Handler{Payments: payments}
	http.HandleFunc("GET /balance", h.GetBalance)
	http.HandleFunc("POST /send", h.Send)
	http.HandleFunc("POST /accounts", h.CreateAccount)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
