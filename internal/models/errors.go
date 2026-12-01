package models

import "errors"

var (
	ErrNoOwnerName = errors.New("owner's name is empty, please input a name for the owner of the bank account")
)
