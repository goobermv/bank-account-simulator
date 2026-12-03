package models

import "errors"

var (
	ErrNoOwnerName        = errors.New("owner's name is empty, please input a name for the owner of the bank account")
	ErrNoAccountsExist    = errors.New("no accounts exist at this moment")
	ErrNonExistentAccount = errors.New("Account with such owner does not exist")
)
