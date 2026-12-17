package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cli-todo/internal/todo"
)

func sampleTask(id int, text string, done bool) todo.Task {
	return todo.Task{
		ID:      id,
		Text:    text,
		Done:    done,
		Created: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func sampleList() todo.TaskList {
	return todo.TaskList{TaskList: []todo.Task{
		sampleTask(1, "buy milk", false),
		sampleTask(2, "write tests", true),
	}}
}

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	want := sampleList()

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(got.TaskList) != len(want.TaskList) {
		t.Fatalf("len = %d, want %d", len(got.TaskList), len(want.TaskList))
	}
	for i := range want.TaskList {
		w, g := want.TaskList[i], got.TaskList[i]
		if g.ID != w.ID || g.Text != w.Text || g.Done != w.Done {
			t.Errorf("task %d = %+v, want %+v", i, g, w)
		}
		// Compare instants with Equal: JSON drops the monotonic clock.
		if !g.Created.Equal(w.Created) {
			t.Errorf("task %d Created = %v, want %v", i, g.Created, w.Created)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if len(got.TaskList) != 0 {
		t.Fatalf("got %d tasks, want 0", len(got.TaskList))
	}
}

func TestLoadEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}
	if len(got.TaskList) != 0 {
		t.Fatalf("got %d tasks, want 0", len(got.TaskList))
	}
}

func TestLoadCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.json")
	const garbage = "not json"
	if err := os.WriteFile(path, []byte(garbage), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load: expected error for corrupt file, got nil")
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not mention path %q", err.Error(), path)
	}

	// The corrupt file must be left untouched.
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("re-read: %v", readErr)
	}
	if string(data) != garbage {
		t.Errorf("file was modified: %q", string(data))
	}
}

func TestSaveOverwritesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	first := todo.TaskList{TaskList: []todo.Task{sampleTask(1, "first", false)}}
	second := todo.TaskList{TaskList: []todo.Task{sampleTask(2, "second", true)}}

	if err := Save(path, first); err != nil {
		t.Fatalf("first Save: %v", err)
	}
	if err := Save(path, second); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(got.TaskList) != 1 {
		t.Fatalf("len = %d, want 1", len(got.TaskList))
	}
	task := got.TaskList[0]
	if task.ID != 2 || task.Text != "second" || !task.Done {
		t.Fatalf("got %+v, want second task", task)
	}
}

func TestSaveLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todos.json")

	if err := Save(path, sampleList()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := Save(path, sampleList()); err != nil {
		t.Fatalf("Save again: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "todos.json" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("dir contains %v, want only todos.json", names)
	}
}

func TestDefaultPath(t *testing.T) {
	p, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath: %v", err)
	}
	if !filepath.IsAbs(p) {
		t.Errorf("path %q is not absolute", p)
	}
	if filepath.Base(p) != ".todos.json" {
		t.Errorf("base = %q, want .todos.json", filepath.Base(p))
	}
}
