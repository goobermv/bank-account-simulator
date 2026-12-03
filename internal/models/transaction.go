package models

import "time"

const (
	TypeAccountCreation = "Account creation"
	TypeDeposit         = "Deposit"
	TypeWithdraw        = "Withdraw"
)

type Transaction struct {
	TransactionID   int       `json:"transaction_id"`
	TransactionType string    `json:"transaction_type"`
	Amount          float64   `json:"amount"`
	AccountBalance  float64   `json:"account_balance"`
	Time            time.Time `json:"time"`
}
