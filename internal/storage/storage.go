package storage

import (
	"os"
	"path/filepath"
)

func DefualtPath() (string, error) {
	homeDir, err := os.UserHomeDir();
	if err != nil {
		return "", err
	}

	return filepath.Join(homeDir, "todos.json"), nil
}