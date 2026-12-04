package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/goobermv/bank-account-simulator/internal/models"
)

func ToJSON(accounts []models.Account) error {
	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal into JSON: %w", err)
	}

	err = os.WriteFile("data/accounts.json", data, 0644)
	if err != nil {
		return fmt.Errorf("Failed to write to file: %w", err)
	}

	return nil
}

func FromJSON() ([]models.Account, error) {
	data, err := os.ReadFile("data/accounts.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return []models.Account{}, nil
	}

	var accountList []models.Account

	if err := json.Unmarshal(data, &accountList); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from file: %w", err)
	}

	return accountList, nil
}
