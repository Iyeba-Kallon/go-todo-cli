package todo

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Task represents a single to-do item.
type Task struct {
	Name string `json:"name"`
	Done bool   `json:"done"`
}

const filename = "tasks.json"

// LoadTasks reads tasks from the tasks.json file.
func LoadTasks() ([]Task, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return []Task{}, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// SaveTasks writes tasks to the tasks.json file.
func SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// AddTask adds a new task to the list.
func AddTask(tasks []Task, name string) []Task {
	return append(tasks, Task{Name: name, Done: false})
}

// ListTasks prints all tasks to the console.
func ListTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks yet! Add one with 'todo add <task>'.")
		return
	}

	fmt.Println("Your Tasks:")
	for i, task := range tasks {
		status := " "
		if task.Done {
			status = "x"
		}
		fmt.Printf("%d. [%s] %s\n", i+1, status, task.Name)
	}
}

// MarkDone marks a task as done based on its 1-indexed number.
func MarkDone(tasks []Task, indexStr string) ([]Task, error) {
	idx, err := strconv.Atoi(indexStr)
	if err != nil {
		return nil, fmt.Errorf("invalid task number: %s", indexStr)
	}

	idx-- // Convert to 0-indexed
	if idx < 0 || idx >= len(tasks) {
		return nil, fmt.Errorf("task number out of range: %d", idx+1)
	}

	tasks[idx].Done = true
	fmt.Printf("✅ Mark as done: \"%s\"\n", tasks[idx].Name)
	return tasks, nil
}

// DeleteTask removes a task from the list based on its 1-indexed number.
func DeleteTask(tasks []Task, indexStr string) ([]Task, error) {
	idx, err := strconv.Atoi(indexStr)
	if err != nil {
		return nil, fmt.Errorf("invalid task number: %s", indexStr)
	}

	idx-- // Convert to 0-indexed
	if idx < 0 || idx >= len(tasks) {
		return nil, fmt.Errorf("task number out of range: %d", idx+1)
	}

	taskName := tasks[idx].Name
	tasks = append(tasks[:idx], tasks[idx+1:]...)
	fmt.Printf("🗑️ Deleted: \"%s\"\n", taskName)
	return tasks, nil
}
