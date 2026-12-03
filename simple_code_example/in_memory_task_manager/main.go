package main

import (
	"fmt"
	"math/rand"
)

type Task struct {
	ID        int
	Title     string
	Completed bool
}

var taskMap map[int]Task = make(map[int]Task)

func (t *Task) CreateTask(Title string, Completed bool) (*Task, error) {
	ID := rand.Intn(1000000000000000)
	returnTask := &Task{
		ID:        ID,
		Title:     Title,
		Completed: Completed,
	}
	if taskVal, ok := taskMap[ID]; ok {
		return &taskVal, fmt.Errorf("Task with current ID already exists.Retry Again.")
	} else {
		taskMap[ID] = *returnTask
	}
	return returnTask, nil
}

func (t *Task) UpdateTask(ID int, Title string, Completed bool) error {
	returnTask := &Task{
		ID:        ID,
		Title:     Title,
		Completed: Completed,
	}
	if _, ok := taskMap[ID]; ok {
		taskMap[ID] = *returnTask
	} else {
		fmt.Printf("no such Task of that ID;nothing updated")
		return fmt.Errorf("error while updating.ID doesnot exist")
	}
	return nil
}
func (t *Task) DeleteByID(ID int) {
	delete(taskMap, ID)

}

func (t *Task) GetByID(ID int) (Task, error) {

	if taskVal, ok := taskMap[ID]; ok {
		return taskVal, nil
	}
	return Task{}, fmt.Errorf("non existing ID")
}

func main() {

}
