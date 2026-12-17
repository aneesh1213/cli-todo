package todo

import (
	"fmt"
	"strings"
	"time"
)

type Task struct {
	ID           int             `json:"id"`
	Text         string          `json:"text"`
	Done         bool            `json:"done"`
	Created      time.Time       `json:"created_at"`
}


type TaskList struct {
	TaskList        []Task            `json:"task"`
}

// func add to the list 

func Add(list TaskList, text string) (TaskList, error){
	text = strings.TrimSpace(text)
	if text == "" {
		return list, fmt.Errorf("task text cannot be empty")
	}
	nextId := 0;

	for _, i := range list.TaskList {
		nextId = max(nextId, i.ID)
	}
	nextId++;

	newTodo := Task{
		ID: nextId, 
		Text: text,
		Done: false,
		Created: time.Now(),
	}

	
	list.TaskList = append(list.TaskList, newTodo)
	return list, nil;
}


// add markdone

func MarkDone(list TaskList, id int) (TaskList, error) {

	if id <= 0{
		return list, fmt.Errorf("invalid task id: %d", id)
	}
	for idx := range list.TaskList {
		if list.TaskList[idx].ID == id{
			list.TaskList[idx].Done = true
			return list, nil
		}
	}

	return list, fmt.Errorf("no task with id %d", id)
}


// remove task


func Remove(list TaskList, id int ) (TaskList, error ){
	if id <= 0 {
		return list, fmt.Errorf("invalid task id: %d", id)
	}

	for i := range list.TaskList {
		if list.TaskList[i].ID == id {
			list.TaskList = append(list.TaskList[:i], list.TaskList[i+1:]...)
			return list, nil
		}
	}

	return list, fmt.Errorf("no task with id %d", id)
}