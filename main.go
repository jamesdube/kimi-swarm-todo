package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoStore struct {
	mu    sync.RWMutex
	todos []Todo
	nextID int
}

var store = &TodoStore{
	todos:  []Todo{},
	nextID: 1,
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/todos", handleTodos)
	mux.HandleFunc("/todos/", handleTodoByID)

	fmt.Println("Todo API server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listTodos(w, r)
	case http.MethodPost:
		createTodo(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleTodoByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/todos/"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		getTodo(w, r, id)
	case http.MethodPut:
		updateTodo(w, r, id)
	case http.MethodDelete:
		deleteTodo(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func listTodos(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.todos)
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	var todo Todo
	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	store.mu.Lock()
	todo.ID = store.nextID
	store.nextID++
	store.todos = append(store.todos, todo)
	store.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func getTodo(w http.ResponseWriter, r *http.Request, id int) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	for _, todo := range store.todos {
		if todo.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(todo)
			return
		}
	}
	http.Error(w, "Not found", http.StatusNotFound)
}

func updateTodo(w http.ResponseWriter, r *http.Request, id int) {
	var updated Todo
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	for i, todo := range store.todos {
		if todo.ID == id {
			updated.ID = id
			store.todos[i] = updated
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updated)
			return
		}
	}
	http.Error(w, "Not found", http.StatusNotFound)
}

func deleteTodo(w http.ResponseWriter, r *http.Request, id int) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for i, todo := range store.todos {
		if todo.ID == id {
			store.todos = append(store.todos[:i], store.todos[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Not found", http.StatusNotFound)
}
