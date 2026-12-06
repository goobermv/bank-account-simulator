package service

import (
	"fmt"

	"github.com/goobermv/bank-account-simulator/internal/models"
	"github.com/goobermv/bank-account-simulator/internal/storage"
)

/*
type AccountRepository interface {
	CreateAccount(owner string) error
	GetBalance(owner string) error
	Deposit(owner string, amount float64) error
	Withdraw(owner string, amount float64) error
	GetTransactions(owner string) error
}

type AccountService struct {
	accountRepo AccountRepository
}

func NewAccountService(accountRepo AccountRepository) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
	}
}
*/

func CreateAccount(owner string) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}

	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	var maxID int

	for _, account := range accountList {
		if account.Owner == owner {
			fmt.Println("Account with this name already exists, try another name.")
			return models.ErrNameAlreadyExists
		}
		if account.ID > maxID {
			maxID = account.ID
		}
	}

	var transactionList []models.Transaction
	transaction := CreateNewTransaction(0, models.TypeAccountCreation, 0, 0)
	transactionList = append(transactionList, *transaction)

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

func GetBalance(owner string) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}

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

	fmt.Println("No account under this name found.")
	return models.ErrNonExistentAccount
}

func Deposit(owner string, amount float64) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}
	if amount == 0 {
		return models.ErrDepositZero
	}

	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	if len(accountList) == 0 {
		return models.ErrNoAccountsExist
	}

	for i, account := range accountList {
		if account.Owner == owner {
			fmt.Println("Account found!\nUpdating account balance..")

			accountList[i].Balance += amount

			var maxID int

			for _, transaction := range account.Transactions {
				if transaction.TransactionID > maxID {
					maxID = transaction.TransactionID
				}
			}

			newTransaction := CreateNewTransaction(maxID, models.TypeDeposit, amount, accountList[i].Balance)
			accountList[i].Transactions = append(account.Transactions, *newTransaction)

			if err := storage.ToJSON(accountList); err != nil {
				return err
			}

			fmt.Println("Balance updated.\nAccount balance: $", accountList[i].Balance)
			return nil
		}
	}

	fmt.Println("No account with this name found.")
	return models.ErrNonExistentAccount
}

func Withdraw(owner string, amount float64) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}
	if amount == 0 {
		return models.ErrWithdrawZero
	}

	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	if len(accountList) == 0 {
		return models.ErrNoAccountsExist
	}

	for i, account := range accountList {
		if account.Owner == owner {
			fmt.Println("Account found!\nUpdating account balance..")

			if account.Balance < amount {
				fmt.Println("Insufficient Funds")
				return models.ErrInsufficientFunds
			}

			accountList[i].Balance = accountList[i].Balance - amount

			var maxID int

			for _, transaction := range account.Transactions {
				if transaction.TransactionID > maxID {
					maxID = transaction.TransactionID
				}
			}

			newTransaction := CreateNewTransaction(maxID, models.TypeWithdraw, amount, accountList[i].Balance)
			accountList[i].Transactions = append(account.Transactions, *newTransaction)

			if err := storage.ToJSON(accountList); err != nil {
				return err
			}

			fmt.Println("Balance updated.\nAccount balance: $", accountList[i].Balance)
			return nil
		}
	}

	fmt.Println("No account with this name found.")
	return models.ErrNonExistentAccount
}

func GetTransactions(owner string) error {
	if owner == "" {
		return models.ErrNoOwnerName
	}

	accountList, err := storage.FromJSON()
	if err != nil {
		return err
	}

	if len(accountList) == 0 {
		return models.ErrNoAccountsExist
	}

	for _, account := range accountList {
		if account.Owner == owner {
			fmt.Println("Account found!\nAccount transactions:")

			for _, transaction := range account.Transactions {
				fmt.Printf("ID: %d | %s | Amount: %f | Balance: %f | Time: "+transaction.Time.Format("2006-01-02 15:04:05\n"),
					transaction.TransactionID, transaction.TransactionType, transaction.Amount, transaction.AccountBalance)
			}

			return nil
		}
	}

	fmt.Println("No account with this name found.")
	return models.ErrNonExistentAccount
}
