package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

func ToJSON[T any](filename string, data T) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal into JSON: %w", err)
	}

	err = os.WriteFile(filename, bytes, 0644)
	if err != nil {
		return fmt.Errorf("Failed to write to file %s: %w", filename, err)
	}

	return nil
}

func FromJSON[T any](filename string) (T, error) {
	var data T

	bights, err := os.ReadFile(filename)
	if err != nil {
		return data, fmt.Errorf("failed to read file %s: %w", filename, err)
	}

	if len(bytes.TrimSpace(bights)) == 0 {
		return data, nil
	}

	if err := json.Unmarshal(bights, &data); err != nil {
		return data, fmt.Errorf("failed to parse JSON from file %s: %w", filename, err)
	}

	return data, nil
}
