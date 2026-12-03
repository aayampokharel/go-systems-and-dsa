package main

import (
	"fmt"
)

type Task struct {
	ID        int
	Title     string
	Completed bool
}
type TaskManager struct {
	taskMap map[int]Task
	nextID  int
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		taskMap: make(map[int]Task),
		nextID:  0,
	}
}
func (t *TaskManager) CreateTask(title string, completed bool) (Task, error) {
	if title == "" {
		return Task{}, fmt.Errorf("empty title")
	}
	t.nextID++
	id := t.nextID
	returnTask := Task{
		ID:        id,
		Title:     title,
		Completed: completed,
	}

	t.taskMap[id] = returnTask
	return returnTask, nil
}

func (t *TaskManager) UpdateTask(id int, title string, completed bool) error {
	if title == "" {
		return fmt.Errorf("empty title")
	}
	returnTask := Task{
		ID:        id,
		Title:     title,
		Completed: completed,
	}
	if _, ok := t.taskMap[id]; ok {
		t.taskMap[id] = returnTask
		return nil
	}

	return fmt.Errorf("error while updating.ID doesnot exist")

}
func (t *TaskManager) DeleteByID(id int) error {

	if _, ok := t.taskMap[id]; ok {

		delete(t.taskMap, id)
		return nil
	}
	return fmt.Errorf("couldnot find ID")

}

func (t *TaskManager) GetByID(id int) (Task, error) {

	if taskVal, ok := t.taskMap[id]; ok {
		return taskVal, nil
	}
	return Task{}, fmt.Errorf("non existing id")
}

func main() {

}
