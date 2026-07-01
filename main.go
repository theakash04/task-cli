package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const TodoSaveFile = "todos.json"

type TodoStatus string

const (
	StatusTodo       TodoStatus = "todo"
	StatusInProgress TodoStatus = "in-progress"
	StatusDone       TodoStatus = "done"
)

type Todo struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	Status      TodoStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Store struct {
	LastID int    `json:"last_id"`
	Todos  []Todo `json:"todos"`
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: <command> [arguments]")
		fmt.Println("Commands:")
		fmt.Println("  add <task>                - Add a new task")
		fmt.Println("  update <id> <new task>    - Update an existing task")
		fmt.Println("  del <id>                  - Delete a task")
		fmt.Println("  <mark-in-progress | working> <id>     - Mark a task as in-progress")
		fmt.Println("  <mark-done | done> <id>            - Mark a task as done")
		fmt.Println("  list <status|all>         - List tasks by status (todo, in-progress, done, all)")
		return
	}
	cmd := args[1]

	switch cmd {
	case "add":
		if len(args) < 3 {
			fmt.Println("Usage: add <task>")
			return
		}
		task := strings.Join(args[2:], " ")
		createTodo(task)
	case "update":
		if len(args) < 4 {
			fmt.Println("Usage: add <task>")
			return
		}
		id, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			log.Fatal("Invalid ID")
			panic(err)
		}
		task := strings.Join(args[2:], "")
		updateTodo(id, task)
	case "del":
		if len(args) < 3 {
			fmt.Println("Usage: add <task>")
			return
		}
		id, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			log.Fatal("Invalid ID")
			panic(err)
		}
		deleteTodo(id)
	case "mark-in-progress", "working":
		id, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			log.Fatal("Invalid ID")
			panic(err)
		}
		changeStatus(id, StatusInProgress)
	case "mark-done", "done":
		id, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			log.Fatal("Invalid ID")
			panic(err)
		}
		changeStatus(id, StatusDone)
	case "list":
		if len(args) < 3 {
			fmt.Println("Usage: list <todo|in-progress|done|all>")
			return
		}
		status := args[2]

		switch status {
		case "todo", "pending":
			status := StatusTodo
			getAllTodo(&status)
		case "in-progress":
			status := StatusInProgress
			getAllTodo(&status)
		case "done":
			status := StatusDone
			getAllTodo(&status)
		case "all":
			getAllTodo(nil)
		default:
			fmt.Println("Invalid status. Valid options are: todo, in-progress, done")
			return
		}
	default:
		fmt.Println("Invalid command")
	}
}

func createTodo(desc string) {
	store, err := LoadFile()
	if err != nil {
		log.Fatalf("Failed to load todos: %v", err)
		panic(err)
	}

	store.LastID++

	todo := Todo{
		ID:          store.LastID,
		Description: desc,
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	store.Todos = append(store.Todos, todo)
	err = writeTodoToFile(store)
	if err != nil {
		log.Fatalf("Failed to save todo: %v", err)
		panic(err)
	}
}

func updateTodo(id int64, desc string) {
	store, err := LoadFile()
	if err != nil {
		log.Fatalf("Failed to load todo: %v", err)
		panic(err)
	}

	for i, todo := range store.Todos {
		if todo.ID == int(id) {
			store.Todos[i].Description = desc
			store.Todos[i].UpdatedAt = time.Now()

			err = writeTodoToFile(store)
			if err != nil {
				log.Fatalf("Failed to update todo: %v", err)
				panic(err)
			}
			fmt.Printf("Updated todo with ID %d\n", id)
			return
		}
	}

	fmt.Println("Todo Not Found with ID", id)
}

func changeStatus(id int64, status TodoStatus) {
	store, err := LoadFile()
	if err != nil {
		log.Fatalf("Failed to load todos: %v", err)
		panic(err)
	}
	for i, todo := range store.Todos {
		if todo.ID == int(id) {
			store.Todos[i].Status = status
			store.Todos[i].UpdatedAt = time.Now()
			err = writeTodoToFile(store)
			if err != nil {
				log.Fatalf("Failed to update todo: %v", err)
				panic(err)
			}
			fmt.Printf("Updated status of todo with ID %d to %s\n", id, status)
			return
		}
	}
	fmt.Println("Todo Not Found with ID", id)
}

func deleteTodo(id int64) {
	store, err := LoadFile()
	if err != nil {
		log.Fatalf("Failed to load todos: %v", err)
		panic(err)
	}
	for i, todo := range store.Todos {
		if todo.ID == int(id) {
			store.Todos = append(store.Todos[:i], store.Todos[i+1:]...)
			err = writeTodoToFile(store)
			if err != nil {
				log.Fatalf("Failed to save todo: %v", err)
				panic(err)
			}
			fmt.Printf("Deleted todo with ID %d\n", id)
			return
		}
	}
	fmt.Printf("Todo with ID %d not found\n", id)
}

func getAllTodo(status *TodoStatus) {
	store, err := LoadFile()
	if err != nil {
		log.Fatalf("Failed to load todos: %v", err)
		panic(err)
	}

	if len(store.Todos) == 0 {
		fmt.Println("All Todos are completed! 🎉")
		return
	}

	for _, todo := range store.Todos {
		if status == nil || todo.Status == *status {
			fmt.Printf("%v: [%s] ->  %s.\n",
				todo.ID, todo.Status, todo.Description)
		}
	}
}

func LoadFile() (*Store, error) {
	data, err := os.ReadFile(TodoSaveFile)
	if os.IsNotExist(err) {
		return &Store{LastID: 0, Todos: []Todo{}}, nil
	}
	if err != nil {
		log.Fatalf("Failed to read todos from file: %v", err)
		return nil, err
	}

	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		log.Fatalf("Failed to unmarshal todos: %v", err)
		return nil, err
	}

	return &store, nil
}

func writeTodoToFile(store *Store) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal todos: %v", err)
		return err
	}

	err = os.WriteFile(TodoSaveFile, data, 0644)
	if err != nil {
		log.Fatalf("Failed to write todos to file: %v", err)
		return err
	}
	return nil
}
