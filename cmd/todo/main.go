package main

import (
	"fmt"
	"os"
	"go-todo-cli/internal/todo"
)

func main() {
	// Load existing tasks from the JSON file
	tasks, err := todo.LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		os.Exit(1)
	}

	// We need at least one argument (the command)
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	command := os.Args[1]

	switch command {
	case "add":
		// "add" needs a task name after it: go run . add "Buy groceries"
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo add <task name>")
			os.Exit(1)
		}
		taskName := os.Args[2]
		tasks = todo.AddTask(tasks, taskName)
		todo.SaveTasks(tasks)
		fmt.Printf("✅ Added: \"%s\"\n", taskName)

	case "list":
		todo.ListTasks(tasks)

	case "done":
		// "done" needs a task number: go run . done 1
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo done <task number>")
			os.Exit(1)
		}
		tasks, err = todo.MarkDone(tasks, os.Args[2])
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		todo.SaveTasks(tasks)

	case "delete":
		// "delete" needs a task number: go run . delete 1
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo delete <task number>")
			os.Exit(1)
		}
		tasks, err = todo.DeleteTask(tasks, os.Args[2])
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		todo.SaveTasks(tasks)

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`
Todo CLI - A simple task manager

Commands:
  add <task>      Add a new task
  list            List all tasks
  done <number>   Mark a task as done
  delete <number> Delete a task

Examples:
  go run ./cmd/todo add "Buy groceries"
  go run ./cmd/todo list
  go go run ./cmd/todo done 1
  go run ./cmd/todo delete 2
`)
}
