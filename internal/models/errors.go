package models

import "errors"

var (
	ErrNoOwnerName            = errors.New("owner's name is empty, please input a name for the owner of the bank account")
	ErrNoAccountsExist        = errors.New("no accounts exist at this moment")
	ErrNonExistentAccount     = errors.New("account with such owner does not exist")
	ErrInsufficientFunds      = errors.New("not enough money in account to withdraw this amount")
	ErrInterfaceLaunchFailed  = errors.New("interface launch failed")
	ErrFailedStringConversion = errors.New("failed to convert string to float")
	ErrScanFailed             = errors.New("failed to scan input")
	ErrNameAlreadyExists      = errors.New("an account with this name already exists")
	ErrDepositZero            = errors.New("cannot deposit $0.00")
	ErrWithdrawZero           = errors.New("cannot withdraw $0.00")
)
