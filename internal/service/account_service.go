package service

import (
	"fmt"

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

	accountList, err := storage.FromJSON[[]models.Account]("accounts.json")
	if err != nil {
		return err
	}

	var maxID int

	for _, account := range accountList {
		if account.ID > maxID {
			maxID = account.ID
		}
	}

	account := models.Account{
		ID:           maxID + 1,
		Owner:        owner,
		Balance:      float64(0),
		Transactions: nil, // тут нужно продумать как это сделать
	}

	accountList = append(accountList, account)
	if err := storage.ToJSON("accounts.json", accountList); err != nil {
		return err
	}

	fmt.Println("\nAccount created successfully")
	return nil
}

func (s *Service) GetBalance() error {

}

func (s *Service) Deposit(amount float64) error

func (s *Service) Withdraw(amount float64) error

func (s *Service) GetTransactions() error
