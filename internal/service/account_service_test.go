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
