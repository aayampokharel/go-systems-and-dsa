```go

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

```

Code design
1. Used a global map: Store the map inside a TaskManager struct instead.
2. Wrong method receiver: CRUD operations should belong to TaskManager, not Task.
3. Unused receiver: Your t receiver was never actually used.
4. No constructor: Create a NewTaskManager() function to initialize the map.
ID generation
5. Used random IDs: rand.Intn() can generate duplicate IDs.
6. Unnecessary randomness: Use an incrementing nextID counter instead.
Error handling
7. Didn't validate empty titles: Reject empty or invalid task titles.
8. Mixed printing and returning errors: Return errors; let the caller decide whether to print them.
9. Delete didn't check existence: Your DeleteByID() silently succeeds even if the ID doesn't exist.
10. Inconsistent error handling: All operations that can fail should return appropriate errors.
Go fundamentals
11. Unnecessary pointer return: Returning *Task isn't needed here; return Task by value.
12. Struct copying: taskMap[ID] = *returnTask stores a copy, not the same object referenced by returnTask.
13. Unnecessary else: After returning from an if branch, you can often avoid else.
14. Verbose map declaration: Prefer:
    taskMap := make(map[int]Task)
    
    
    or initialize it inside the constructor.
Missing functionality
15. Didn't implement GetAll: The original requirements included retrieving all tasks.
16. No unit tests: You should test successful operations and failure cases.