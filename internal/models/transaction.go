package models

import "time"

type Transaction struct {
	TransactionID   int       `json:"transaction_id"`
	TransactionType string    `json:"transaction_type"`
	Amount          string    `json:"amount"`
	Time            time.Time `json:"time"`
}
