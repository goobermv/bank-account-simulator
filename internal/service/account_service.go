package service

import (
	"fmt"
	"time"

	"github.com/goobermv/bank-account-simulator/internal/models"
	"github.com/goobermv/bank-account-simulator/storage"
)

type AccountRepository interface {
	CreateAccount(owner string) error
	GetBalance(owner string) error
	Deposit(owner string, amount float64) error
	Withdraw(owner string, amount float64) error
	GetTransactions(owner string) error
}

type Service struct {
	accountRepo AccountRepository
}

func NewService(accountRepo AccountRepository) *Service {
	return &Service{
		accountRepo: accountRepo,
	}
}

func (s *Service) CreateAccount(owner string) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}

	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	var maxID int

	for _, account := range accountList {
		if account.ID > maxID {
			maxID = account.ID
		}
	}

	transactionList := []models.Transaction{
		models.Transaction{
			TransactionID:   1,
			TransactionType: "Account creation",
			Amount:          0.00,
			AccountBalance:  0.00,
			Time:            time.Now(),
		},
	}

	account := models.Account{
		ID:           maxID + 1,
		Owner:        owner,
		Balance:      float64(0),
		Transactions: transactionList,
	}

	accountList = append(accountList, account)
	if err := storage.ToJSON(accountList); err != nil {
		return err
	}

	fmt.Println("\nAccount created successfully")
	return nil
}

func (s *Service) GetBalance(owner string) error {
	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	if len(accountList) == 0 {
		return models.ErrNoAccountsExist
	}

	for _, account := range accountList {
		if account.Owner == owner {
			fmt.Println("Account found!\nAccount balance: $", account.Balance)
			return nil
		}
	}

	return models.ErrNonExistentAccount
}

func (s *Service) Deposit(amount float64) error

func (s *Service) Withdraw(amount float64) error

func (s *Service) GetTransactions() error
