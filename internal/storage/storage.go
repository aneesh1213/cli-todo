package storage

import (
	"cli-todo/internal/todo"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func DefaultPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(homeDir, ".todos.json"), nil
}

func Load(filename string) (todo.TaskList, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return todo.TaskList{}, nil
		}

		return todo.TaskList{}, err

	}

	if len(data) == 0 {
		return todo.TaskList{}, nil
	}

	var todos todo.TaskList
	if err := json.Unmarshal(data, &todos); err != nil {
		return todo.TaskList{}, fmt.Errorf("corrupt todo file at %s: %w", filename, err)
	}

	return todos, nil

}

// add save function naive approach

func Save(filename string, todos todo.TaskList) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}

	// create temp file for atomic save
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".todo-*.tmp")

	if err != nil {
		return err
	}

	tmpName := tmp.Name()

	// write case
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}

	// close case

	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	// renmae part

	if err := os.Rename(tmpName, filename); err != nil {
		os.Remove(tmpName)
		return err
	}

	return nil
}
