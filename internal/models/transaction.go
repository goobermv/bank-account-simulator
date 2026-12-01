package models

import "time"

type Transaction struct {
	TransactionID   int       `json:"transaction_id"`
	TransactionType string    `json:"transaction_type"`
	Amount          int       `json:"amount"`
	AccountBalance  int       `json:"account_balance"`
	Time            time.Time `json:"time"`
}
