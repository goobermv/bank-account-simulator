package service

import (
	"time"

	"github.com/goobermv/bank-account-simulator/internal/models"
)

/*
type TransactionRepository interface {
	CreateNewTransaction(id int, transactionType string, amount, accountBalance float64) (*models.Transaction)
}

type TransactionService struct {
	transactionRepo TransactionRepository
}

func NewTransactionSerivce(transactionRepo TransactionRepository) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
	}
}
*/

func CreateNewTransaction(id int, transactionType string, amount, accountBalance float64) *models.Transaction {
	transaction := &models.Transaction{
		TransactionID:   id + 1,
		TransactionType: transactionType,
		Amount:          amount,
		AccountBalance:  accountBalance,
		Time:            time.Now(),
	}

	return transaction
}
