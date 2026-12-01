package service

import "github.com/goobermv/bank-account-simulator/internal/models"

type AccountRepository interface {
	CreateAccount(owner string) error
	GetBalance() error
	Deposit(amount float64) error
	Withdraw(amount float64) error
	GetTransactions() error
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

	return nil
}

func (s *Service) GetBalance() error

func (s *Service) Deposit(amount float64) error

func (s *Service) Withdraw(amount float64) error

func (s *Service) GetTransactions() error
