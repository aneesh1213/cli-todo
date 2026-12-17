package storage

import (
	"cli-todo/internal/todo"
	"encoding/json"
	"errors"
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


func Load(filename string) (todo.TaskList, error){
	data, err := os.ReadFile(filename);
	if err != nil {
		if errors.Is(err, os.ErrNotExist){
			return todo.TaskList{}, nil;
		}

		return  todo.TaskList{}, err
		
	}

	if len(data) == 0 {
		return todo.TaskList{}, nil
	}

	var todos todo.TaskList;
	if err := json.Unmarshal(data, &todos); err != nil {

		return todo.TaskList{}, err
	}

	return todos, nil

}

// add save function naive approach

func Save(filename string, todos todo.TaskList) error {
	data, err := json.MarshalIndent(todos, "", "  ");
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}