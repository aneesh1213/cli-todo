package main

import (
	"cli-todo/internal/storage"
	"cli-todo/internal/todo"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const usage = `todo — a tiny to-do list

Usage:
  todo add <text...>     add a task
  todo list              list tasks
  todo done <id>         mark a task done
  todo rm <id>           remove a task
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 1
	}

	cmd := args[0]
	rest := args[1:]

	path, err := storage.DefaultPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	switch cmd {
	case "add":
		return cmdAdd(path, rest)
	case "list":
		return cmdList(path, rest)
	case "done":
		return cmdDone(path, rest)
	case "rm":
		return cmdRm(path, rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", cmd, usage)
		return 1
	}

}

// commands

// 1.add

func cmdAdd(path string, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: todo add <text...>")
		return 1
	}

	// Join so `todo add buy milk` works without quotes.
	text := strings.Join(args, " ")

	list, err := storage.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	list, err = todo.Add(list, text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if err := storage.Save(path, list); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	// Add appends, so the new task is the last one.
	created := list.TaskList[len(list.TaskList)-1]
	fmt.Printf("added task %d: %s\n", created.ID, created.Text)
	return 0
}

func cmdList(path string, args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "usage: todo list")
		return 1
	}

	list, err := storage.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	if len(list.TaskList) == 0 {
		fmt.Println("no tasks")
		return 0
	}

	for _, task := range list.TaskList {
		mark := "[ ]"
		if task.Done {
			mark = "[x]"
		}
		fmt.Printf("%s %d. %s\n", mark, task.ID, task.Text)
	}
	return 0
}

func cmdDone(path string, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: todo done <id>")
		return 1
	}
	id, err := parseID(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	list, err := storage.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	list, err = todo.MarkDone(list, id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if err := storage.Save(path, list); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	fmt.Printf("marked task %d done\n", id)
	return 0
}

func cmdRm(path string, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: todo rm <id>")
		return 1
	}
	id, err := parseID(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	list, err := storage.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	list, err = todo.Remove(list, id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if err := storage.Save(path, list); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	fmt.Printf("removed task %d\n", id)
	return 0
}

// ---------- helpers ----------

func parseID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return 0, fmt.Errorf("invalid id: %s", arg)
	}
	if id <= 0 {
		return 0, fmt.Errorf("id must be positive: %d", id)
	}
	return id, nil
}
