package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/goobermv/bank-account-simulator/internal/models"
	"github.com/goobermv/bank-account-simulator/internal/service"
)

func StartInterface() error {
	fmt.Println("=== Bank Account Simulator ===")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nChoose an option:")
		fmt.Println("1 - Create new bank account")
		fmt.Println("2 - Get account balance")
		fmt.Println("3 - Deposit")
		fmt.Println("4 - Withdraw")
		fmt.Println("5 - Get account transaction")
		fmt.Println("0 - Exit")

		fmt.Println("\nChoose an action: ")
		if !scanner.Scan() {
			fmt.Println("\nInput closed. Exiting...")
			return models.ErrScanFailed
		}

		choice, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		if choice == 0 {
			fmt.Println("Exiting program...")
			return nil
		}

		switch choice {
		case 1:
			fmt.Print("\nEnter new account owner: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			owner := scanner.Text()
			service.CreateAccount(owner)

		case 2:
			fmt.Print("\nEnter account owner's name: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			owner := scanner.Text()
			service.GetBalance(owner)

		case 3:
			fmt.Print("\nEnter account owner's name: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			owner := scanner.Text()

			fmt.Print("\nEnter amount to deposit: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				return models.ErrFailedStringConversion
			}

			service.Deposit(owner, amount)

		case 4:
			fmt.Print("\nEnter account owner's name: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			owner := scanner.Text()

			fmt.Print("\nEnter amount to withdraw: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				return models.ErrFailedStringConversion
			}

			service.Withdraw(owner, amount)

		case 5:
			fmt.Print("\nEnter account owner's name: ")
			if !scanner.Scan() {
				return models.ErrScanFailed
			}
			owner := scanner.Text()
			service.GetTransactions(owner)

		default:
			fmt.Println("Unknown option. Try again.")
		}
	}

}
