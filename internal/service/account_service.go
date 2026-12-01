package service

type AccountRepository interface {
	CreateAccount(owner string) error
	GetBalance() error
	Deposit(amount float64) error
	Withdraw(amount float64) error
	GetTransactions() error
}
