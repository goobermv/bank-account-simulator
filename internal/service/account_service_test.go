package service

import (
	"errors"
	"testing"

	"github.com/goobermv/bank-account-simulator/internal/models"
)

func TestCreateAccount(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		wantErr error
	}{
		{
			name:    "empty owner",
			owner:   "",
			wantErr: models.ErrNoOwnerName,
		},
		{
			name:    "account with this owner exists",
			owner:   "Max",
			wantErr: models.ErrNameAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CreateAccount(tt.owner)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("CreateAccount() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetBalance(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		wantErr error
	}{
		{
			name:    "empty owner",
			owner:   "",
			wantErr: models.ErrNoOwnerName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := GetBalance(tt.owner)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetBalance() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDeposit(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		amount  float64
		wantErr error
	}{
		{
			name:    "empty owner",
			owner:   "",
			amount:  100,
			wantErr: models.ErrNoOwnerName,
		},
		{
			name:    "zero deposit",
			owner:   "Jeff",
			amount:  0,
			wantErr: models.ErrDepositZero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Deposit(tt.owner, tt.amount)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Deposit() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		amount  float64
		wantErr error
	}{
		{
			name:    "empty owner",
			owner:   "",
			amount:  100,
			wantErr: models.ErrNoOwnerName,
		},
		{
			name:    "zero withdraw",
			owner:   "Jeff",
			amount:  0,
			wantErr: models.ErrWithdrawZero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Withdraw(tt.owner, tt.amount)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Withdraw() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetTransactions(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		wantErr error
	}{
		{
			name:    "empty owner",
			owner:   "",
			wantErr: models.ErrNoOwnerName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := GetTransactions(tt.owner)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetTransactions() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
