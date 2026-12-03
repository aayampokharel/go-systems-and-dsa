1. In-Memory Task Manager
Beginner
 Structs · Maps · Methods · Interfaces


Build a task manager that supports basic CRUD operations.
type Task struct {
    ID        int
    Title     string
    Completed bool
}


Requirements:
1. Create a task.
2. Get a task by ID.
3. Update a task.
4. Delete a task.
5. Get all tasks.
6. Return errors for invalid input or nonexistent tasks.
7. Generate IDs automatically.
Use a map to store tasks.